// Package objectstore puts files in an object store (an S3 bucket, as Cloudflare R2 has them), each
// under a key in a folder of the bucket that holds its name and the hash of its bytes, and puts the
// catalog of the folder last, whose URLs are those keys at the address of the CDN. It runs the
// `aws` program for the store, so the keys to the store stay in the profile of that program and
// never reach this code. What a catalog holds is the caller's: each medium of tools/worldpush (the
// pictures, the songs and the sounds, the words, the fonts) has its own folder and catalog.
package objectstore

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/huykingsofm/project-b/shared/atomicfile"
)

const (
	// CatalogName is the name of the catalog in its folder, and of the one that is written on the
	// disk for development.
	CatalogName = "catalog.json"
	// ObjectCacheControl is what each object is stored with: a key holds a hash, so an object
	// never changes on its key and a cache may keep it for a year.
	ObjectCacheControl = "public, max-age=31536000, immutable"
	// CatalogCacheControl is what a catalog is stored with: a client asks for it again each time,
	// so that it gets the new objects as soon as they are put.
	CatalogCacheControl = "no-cache"
)

// hashLength is how many hex digits of the sha256 of an object are in its key.
const hashLength = 12

// workers is how many objects are put in the store, or asked of the CDN, at once.
const workers = 8

// contentTypesByExtension are the content types of the extensions that the table of the system may
// not know.
var contentTypesByExtension = map[string]string{
	".ogg": "audio/ogg", ".json": "application/json", ".woff2": "font/woff2",
}

// Key is the key of the object with the name in the folder, whose file has the extension and whose
// bytes have the sum: "ui/cursor" of a ".png" in "images/" is "images/ui/cursor.<hash>.png".
func Key(folder, name, extension string, sum [sha256.Size]byte) string {
	return folder + name + "." + hex.EncodeToString(sum[:])[:hashLength] + extension
}

// ContentTypeOf is the content type that a file is stored with, from its extension.
func ContentTypeOf(filePath string) string {
	extension := strings.ToLower(path.Ext(filePath))
	if kind, known := contentTypesByExtension[extension]; known {
		return kind
	}
	if kind := mime.TypeByExtension(extension); kind != "" {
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

// WriteJSON writes the value as indented JSON to the file, whole or not at all.
func WriteJSON(file string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(file, append(data, '\n'))
}

// Object is a file that goes in the store: its name in the catalog, its file on the disk, and the
// key, the content type and the size that it has in the store.
type Object struct {
	Name        string
	File        string
	Key         string
	ContentType string
	Size        int64
}

// ObjectOf reads the file with the name and works out its key in the folder.
func ObjectOf(folder, name, file string) (Object, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return Object{}, fmt.Errorf("%q: %w", name, err)
	}
	return Object{
		Name: name, File: file, Key: Key(folder, name, path.Ext(file), sha256.Sum256(data)),
		ContentType: ContentTypeOf(file), Size: int64(len(data)),
	}, nil
}

// Store is the bucket and how its program is run: AWS is the program that talks to the store
// (aws), Profile the profile of its keys and Bucket the bucket that the objects go to.
type Store struct {
	AWS, Profile, Bucket string
}

// Upload says what is put in a folder of the store, and how.
type Upload struct {
	Store Store
	// Folder is the folder of the bucket that the objects and the catalog are in ("images/").
	Folder  string
	Objects []Object
	// Catalog is the catalog of the objects, given the URL of each object by its name.
	Catalog func(urlOf func(name string) string) any
	// BaseURL is the address of the CDN in front of the bucket, which the URLs of the catalog
	// start with.
	BaseURL string
	// DeletePrefix, when it is not empty, is where the objects that the catalog no longer names
	// are deleted from, once it is put: the keys under it that are not keys of the objects or of
	// the catalog.
	DeletePrefix string
	// DryRun says what would be done and does none of it: no object is put or deleted.
	DryRun bool
	// Out is where what is done is told.
	Out io.Writer
}

// Result is what an upload did.
type Result struct {
	Uploaded, Present, Deleted int
	Bytes                      int64
}

// Push puts the objects that the bucket has not yet in the folder, then the catalog of every
// object: the catalog is put last, so that it never names an object that is not there. An object
// that the bucket has under its key is not put again. With a prefix to delete from, the keys
// under it that no object has are deleted after the catalog.
func Push(upload Upload) (Result, error) {
	var result Result
	have, err := upload.Store.keysOf(upload.Folder)
	if err != nil {
		return result, err
	}
	catalogKey := upload.Folder + CatalogName
	var missing []Object
	named := map[string]bool{catalogKey: true}
	for _, object := range upload.Objects {
		named[object.Key] = true
		if have[object.Key] {
			result.Present++
			continue
		}
		missing = append(missing, object)
		result.Bytes += object.Size
	}
	var stale []string
	if upload.DeletePrefix != "" {
		for key := range have {
			if strings.HasPrefix(key, upload.DeletePrefix) && !named[key] {
				stale = append(stale, key)
			}
		}
		slices.Sort(stale)
	}
	result.Uploaded, result.Deleted = len(missing), len(stale)
	if upload.DryRun {
		for _, object := range missing {
			fmt.Fprintf(upload.Out, "would put %s as %s (%s, %d bytes)\n",
				object.Name, object.Key, object.ContentType, object.Size)
		}
		for _, key := range stale {
			fmt.Fprintf(upload.Out, "would delete %s\n", key)
		}
		fmt.Fprintf(upload.Out, "dry run: %d to put, %d already there; the catalog is not put\n",
			result.Uploaded, result.Present)
		return result, nil
	}
	if err := upload.Store.putAll(missing); err != nil {
		return Result{}, err
	}
	if err := upload.putCatalog(catalogKey); err != nil {
		return Result{}, err
	}
	for _, key := range stale {
		if _, err := upload.Store.run("s3", "rm", "s3://"+upload.Store.Bucket+"/"+key,
			"--only-show-errors"); err != nil {
			return Result{}, fmt.Errorf("deleting %s: %w", key, err)
		}
	}
	deleted := ""
	if upload.DeletePrefix != "" {
		deleted = fmt.Sprintf(", %d deleted", result.Deleted)
	}
	fmt.Fprintf(upload.Out, "put %d (%d bytes), %d already there%s; the catalog is at %s\n",
		result.Uploaded, result.Bytes, result.Present, deleted,
		StoreURL(upload.BaseURL, catalogKey))
	return result, nil
}

// putCatalog puts the catalog of the objects at the key, each object at the URL of its key at the
// base URL.
func (upload Upload) putCatalog(catalogKey string) error {
	keys := make(map[string]string, len(upload.Objects))
	for _, object := range upload.Objects {
		keys[object.Name] = object.Key
	}
	catalog := upload.Catalog(func(name string) string {
		return StoreURL(upload.BaseURL, keys[name])
	})
	file := filepath.Join(os.TempDir(), fmt.Sprintf("objectstore-catalog-%d.json", os.Getpid()))
	if err := WriteJSON(file, catalog); err != nil {
		return err
	}
	defer os.Remove(file)
	_, err := upload.Store.run("s3", "cp", file, "s3://"+upload.Store.Bucket+"/"+catalogKey,
		"--content-type", "application/json", "--cache-control", CatalogCacheControl,
		"--only-show-errors")
	if err != nil {
		return fmt.Errorf("putting the catalog: %w", err)
	}
	return nil
}

// putAll puts the objects in the bucket, a few at a time, and returns the first error.
func (store Store) putAll(objects []Object) error {
	jobs := make(chan Object)
	var group sync.WaitGroup
	var failure error
	var once sync.Once
	for range min(workers, max(len(objects), 1)) {
		group.Go(func() {
			for object := range jobs {
				if err := store.put(object); err != nil {
					once.Do(func() { failure = err })
				}
			}
		})
	}
	for _, object := range objects {
		jobs <- object
	}
	close(jobs)
	group.Wait()
	return failure
}

func (store Store) put(object Object) error {
	_, err := store.run("s3", "cp", object.File, "s3://"+store.Bucket+"/"+object.Key,
		"--content-type", object.ContentType, "--cache-control", ObjectCacheControl,
		"--only-show-errors")
	if err != nil {
		return fmt.Errorf("putting %s: %w", object.Name, err)
	}
	return nil
}

// keysOf is the keys that the folder of the bucket has.
func (store Store) keysOf(folder string) (map[string]bool, error) {
	out, err := store.run("s3api", "list-objects-v2", "--bucket", store.Bucket,
		"--prefix", folder, "--query", "Contents[].Key", "--output", "json")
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

// run runs the program of the store with its profile, and returns what it printed; its error
// holds what it said when it failed.
func (store Store) run(args ...string) (string, error) {
	command := exec.Command(store.AWS, append(args, "--profile", store.Profile)...)
	var out, problem bytes.Buffer
	command.Stdout, command.Stderr = &out, &problem
	if err := command.Run(); err != nil {
		said := strings.TrimSpace(problem.String())
		return "", fmt.Errorf("%s %s: %w: %s", store.AWS, args[0], err, said)
	}
	return out.String(), nil
}
