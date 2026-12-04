// Package artstore puts the pictures of the catalog of a world in an object store (an S3 bucket,
// as Cloudflare R2 has them), each under a key in the folder of the images that holds its ID and
// the hash of the picture, and puts the catalog last, whose URLs are those keys at the address of
// the CDN. It runs the `aws` program for the store, so the keys to the store stay in the profile
// of that program and never reach this code.
package artstore

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/huykingsofm/project-b/shared/atomicfile"
	"github.com/huykingsofm/project-b/tools/artpush/worldart"
)

const (
	// ImagesFolder is the folder of the bucket that the pictures are in; the other media (music,
	// video) have folders of their own.
	ImagesFolder = "images/"
	// CatalogKey is the key of the catalog: fixed, so that a client finds the newest one.
	CatalogKey = ImagesFolder + "catalog.json"
	// CatalogFile is the name of the catalog that WriteLocal writes.
	CatalogFile = "catalog.json"
	// PictureCacheControl is what each picture is stored with: a key holds a hash, so a picture
	// never changes on its key and a cache may keep it for a year.
	PictureCacheControl = "public, max-age=31536000, immutable"
	// CatalogCacheControl is what the catalog is stored with: a client asks for it again each
	// time, so that it gets the new pictures as soon as they are put.
	CatalogCacheControl = "no-cache"
)

// hashLength is how many hex digits of the sha256 of a picture are in its key.
const hashLength = 12

// workers is how many objects are put in the store, or asked of the CDN, at once.
const workers = 8

// Key is the key of the picture with the ID, whose file has the extension and whose bytes have the
// sum: "ui/cursor" of a ".png" is "images/ui/cursor.<hash>.png".
func Key(id, extension string, sum [sha256.Size]byte) string {
	return ImagesFolder + id + "." + hex.EncodeToString(sum[:])[:hashLength] + extension
}

// ContentTypeOf is the content type that a picture is stored with, from its extension.
func ContentTypeOf(picturePath string) string {
	if kind := mime.TypeByExtension(strings.ToLower(path.Ext(picturePath))); kind != "" {
		return kind
	}
	return "application/octet-stream"
}

// StoreURL is the URL of the object with a key at the address of the CDN: each part of the key
// between slashes is escaped.
func StoreURL(baseURL, key string) string {
	segments := strings.Split(key, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return strings.TrimRight(baseURL, "/") + "/" + strings.Join(segments, "/")
}

// Pictures reads the pictures of the catalog of the art and works out the key of each.
func Pictures(art *worldart.Art) ([]Picture, error) {
	var pictures []Picture
	for _, source := range art.Sources() {
		data, err := os.ReadFile(source.File)
		if err != nil {
			return nil, fmt.Errorf("the picture %q: %w", source.ID, err)
		}
		pictures = append(pictures, Picture{
			Source:      source,
			Key:         Key(source.ID, path.Ext(source.Path), sha256.Sum256(data)),
			ContentType: ContentTypeOf(source.Path), Size: int64(len(data)),
		})
	}
	return pictures, nil
}

// WriteLocal writes the catalog of the art to the directory, for a client that is developed with
// the pictures on the disk: the URL of a picture is the prefix followed by its path counted from
// the cwd of the world, where the server of the page serves that cwd.
func WriteLocal(art *worldart.Art, directory, prefix string) (string, error) {
	catalog := art.Catalog(func(source worldart.Source) string { return prefix + source.Path })
	file := filepath.Join(directory, CatalogFile)
	if err := writeJSON(file, catalog); err != nil {
		return "", err
	}
	return file, nil
}

// Picture is a picture of the catalog with the key that it has in the store.
type Picture struct {
	worldart.Source
	Key         string
	ContentType string
	Size        int64
}

// Options say what is put, where it is put, and how the program of the store is run.
type Options struct {
	Art *worldart.Art
	// BaseURL is the address of the CDN in front of the bucket, which the URLs of the catalog
	// start with.
	BaseURL string
	// AWS is the program that talks to the store (aws), Profile the profile of its keys and Bucket
	// the bucket that the pictures go to.
	AWS, Profile, Bucket string
	// DryRun says what would be done and does none of it: no object is put.
	DryRun bool
	// Out is where what is done is told.
	Out io.Writer
}

// Result is what a push did.
type Result struct {
	Uploaded, Present int
	Bytes             int64
}

// Push puts the pictures that the bucket has not yet in the bucket, then the catalog of every
// picture: the catalog is put last, so that it never names a picture that is not there. A picture
// that the bucket has under its key is not put again.
func Push(o Options) (Result, error) {
	var result Result
	pictures, err := Pictures(o.Art)
	if err != nil {
		return result, err
	}
	have, err := keysOf(o)
	if err != nil {
		return result, err
	}
	var missing []Picture
	for _, picture := range pictures {
		if have[picture.Key] {
			result.Present++
			continue
		}
		missing = append(missing, picture)
		result.Bytes += picture.Size
	}
	result.Uploaded = len(missing)
	if o.DryRun {
		for _, picture := range missing {
			fmt.Fprintf(o.Out, "would put %s as %s (%s, %d bytes)\n",
				picture.ID, picture.Key, picture.ContentType, picture.Size)
		}
		fmt.Fprintf(o.Out, "dry run: %d to put, %d already there; the catalog is not put\n",
			result.Uploaded, result.Present)
		return result, nil
	}
	if err := putAll(o, missing); err != nil {
		return Result{}, err
	}
	if err := putCatalog(o, pictures); err != nil {
		return Result{}, err
	}
	fmt.Fprintf(o.Out, "put %d (%d bytes), %d already there; the catalog is at %s\n",
		result.Uploaded, result.Bytes, result.Present, StoreURL(o.BaseURL, CatalogKey))
	return result, nil
}

// putCatalog puts the catalog of the pictures, each at the URL of its key at the base URL.
func putCatalog(o Options, pictures []Picture) error {
	keys := make(map[string]string, len(pictures))
	for _, picture := range pictures {
		keys[picture.ID] = picture.Key
	}
	catalog := o.Art.Catalog(func(source worldart.Source) string {
		return StoreURL(o.BaseURL, keys[source.ID])
	})
	file := filepath.Join(os.TempDir(), fmt.Sprintf("artpush-catalog-%d.json", os.Getpid()))
	if err := writeJSON(file, catalog); err != nil {
		return err
	}
	defer os.Remove(file)
	_, err := run(o, "s3", "cp", file, "s3://"+o.Bucket+"/"+CatalogKey,
		"--content-type", "application/json", "--cache-control", CatalogCacheControl,
		"--only-show-errors")
	if err != nil {
		return fmt.Errorf("putting the catalog: %w", err)
	}
	return nil
}

// putAll puts the pictures in the bucket, a few at a time, and returns the first error.
func putAll(o Options, pictures []Picture) error {
	jobs := make(chan Picture)
	var group sync.WaitGroup
	var failure error
	var once sync.Once
	for range min(workers, max(len(pictures), 1)) {
		group.Go(func() {
			for picture := range jobs {
				if err := put(o, picture); err != nil {
					once.Do(func() { failure = err })
				}
			}
		})
	}
	for _, picture := range pictures {
		jobs <- picture
	}
	close(jobs)
	group.Wait()
	return failure
}

func put(o Options, picture Picture) error {
	_, err := run(o, "s3", "cp", picture.File, "s3://"+o.Bucket+"/"+picture.Key,
		"--content-type", picture.ContentType, "--cache-control", PictureCacheControl,
		"--only-show-errors")
	if err != nil {
		return fmt.Errorf("putting %s: %w", picture.ID, err)
	}
	return nil
}

// keysOf is the keys that the folder of the images of the bucket has.
func keysOf(o Options) (map[string]bool, error) {
	out, err := run(o, "s3api", "list-objects-v2", "--bucket", o.Bucket, "--prefix", ImagesFolder,
		"--query", "Contents[].Key", "--output", "json")
	if err != nil {
		return nil, fmt.Errorf("listing the bucket: %w", err)
	}
	have := map[string]bool{}
	if text := strings.TrimSpace(out); text != "" && text != "null" {
		var keys []string
		if err := json.Unmarshal([]byte(text), &keys); err != nil {
			return nil, fmt.Errorf("the list of the bucket is not a list of keys: %w", err)
		}
		for _, key := range keys {
			have[key] = true
		}
	}
	return have, nil
}

// writeJSON writes the value as indented JSON to the file, whole or not at all.
func writeJSON(file string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(file, append(data, '\n'))
}
