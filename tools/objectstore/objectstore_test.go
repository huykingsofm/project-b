package objectstore_test

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/tools/objectstore"
	"github.com/huykingsofm/project-b/tools/objectstore/objectstoretest"
)

const baseURL = "https://cdn.example.com"

// someFiles writes files with the names and contents to a directory and returns them as objects
// of the folder "media/", in the order of the names.
func someFiles(t *testing.T, contents map[string]string, names ...string) []objectstore.Object {
	t.Helper()
	dir := t.TempDir()
	var objects []objectstore.Object
	for _, name := range names {
		file := filepath.Join(dir, name+".ogg")
		if err := os.WriteFile(file, []byte(contents[name]), 0o600); err != nil {
			t.Fatal(err)
		}
		object, err := objectstore.ObjectOf("media/", name, file)
		if err != nil {
			t.Fatal(err)
		}
		objects = append(objects, object)
	}
	return objects
}

// upload is an upload of the objects to the fake program, whose catalog is the URL of each object
// by its name, and which deletes from "media/" when it is asked to.
func upload(
	program string, objects []objectstore.Object, deletes, dryRun bool, out *bytes.Buffer,
) objectstore.Upload {
	prefix := ""
	if deletes {
		prefix = "media/"
	}
	return objectstore.Upload{
		Store:  objectstore.Store{AWS: program, Profile: "r2", Bucket: "project-b"},
		Folder: "media/", Objects: objects, BaseURL: baseURL, DeletePrefix: prefix,
		Catalog: func(urlOf func(string) string) any {
			catalog := map[string]string{}
			for _, object := range objects {
				catalog[object.Name] = urlOf(object.Name)
			}
			return catalog
		},
		DryRun: dryRun, Out: out,
	}
}

func TestAKeyIsInItsFolderWithTheNameAndTheHashOfTheBytes(t *testing.T) {
	sum := sha256.Sum256([]byte("cursor"))
	key := objectstore.Key("images/", "ui/cursor", ".png", sum)
	if !strings.HasPrefix(key, "images/ui/cursor.") || !strings.HasSuffix(key, ".png") ||
		len(key) != len("images/ui/cursor..png")+12 {
		t.Fatalf("the key is %q", key)
	}
	if objectstore.Key("images/", "ui/cursor", ".png", sha256.Sum256([]byte("another"))) == key {
		t.Fatal("two files that differ have the same key")
	}
	webp, png := objectstore.ContentTypeOf("a/b.WEBP"), objectstore.ContentTypeOf("c.png")
	ogg := objectstore.ContentTypeOf("music/moonlit-night.ogg")
	if webp != "image/webp" || png != "image/png" || ogg != "audio/ogg" {
		t.Fatalf("content types %q, %q, %q", webp, png, ogg)
	}
	if got := objectstore.StoreURL(baseURL+"/", "images/ui/the cursor.1.png"); got !=
		baseURL+"/images/ui/the%20cursor.1.png" {
		t.Fatalf("the URL is %q", got)
	}
}

func TestASecondPushPutsOnlyTheCatalogAndAChangedFileIsAnotherKey(t *testing.T) {
	program, _, calls := objectstoretest.FakeAWS(t)
	objects := someFiles(t, map[string]string{"a": "a", "b": "b"}, "a", "b")
	var out bytes.Buffer
	if _, err := objectstore.Push(upload(program, objects, false, false, &out)); err != nil {
		t.Fatal(err)
	}
	again, err := objectstore.Push(upload(program, objects, false, false, &out))
	if err != nil || again.Uploaded != 0 || again.Present != 2 {
		t.Fatalf("the second push put %d and found %d, %v", again.Uploaded, again.Present, err)
	}
	changed := someFiles(t, map[string]string{"a": "a", "b": "a new b"}, "a", "b")
	third, err := objectstore.Push(upload(program, changed, false, false, &out))
	if err != nil || third.Uploaded != 1 || third.Present != 1 || third.Deleted != 0 {
		t.Fatalf("a push after a change put %d, found %d, deleted %d, %v",
			third.Uploaded, third.Present, third.Deleted, err)
	}
	log, _ := os.ReadFile(calls)
	if strings.Count(string(log), "\n") != 3+1+2 || strings.Contains(string(log), " rm ") {
		t.Fatalf("the calls were:\n%s", log)
	}
}

func TestAPushThatDeletesRemovesWhatTheCatalogNoLongerNamesAfterTheCatalog(t *testing.T) {
	program, objects, calls := objectstoretest.FakeAWS(t)
	first := someFiles(t, map[string]string{"a": "a", "b": "b"}, "a", "b")
	var out bytes.Buffer
	if _, err := objectstore.Push(upload(program, first, true, false, &out)); err != nil {
		t.Fatal(err)
	}
	second := someFiles(t, map[string]string{"a": "a", "b": "a new b"}, "a", "b")
	result, err := objectstore.Push(upload(program, second, true, false, &out))
	if err != nil || result.Uploaded != 1 || result.Deleted != 1 {
		t.Fatalf("the push put %d and deleted %d, %v", result.Uploaded, result.Deleted, err)
	}
	log, _ := os.ReadFile(calls)
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	last, beforeLast := lines[len(lines)-1], lines[len(lines)-2]
	if !strings.Contains(last, "s3 rm s3://project-b/"+first[1].Key) ||
		!strings.Contains(beforeLast, "s3://project-b/media/catalog.json") {
		t.Fatalf("the old b is not deleted after the catalog:\n%s", log)
	}
	if _, err := os.Stat(filepath.Join(objects, first[1].Key)); err == nil {
		t.Fatal("the old b is still in the bucket")
	}
	if _, err := os.Stat(filepath.Join(objects, second[1].Key)); err != nil {
		t.Fatalf("the new b is not in the bucket: %v", err)
	}
	if !strings.Contains(out.String(), "1 deleted") {
		t.Fatalf("the push said:\n%s", out.String())
	}
}

func TestADryRunSaysWhatItWouldPutAndDeleteAndDoesNothing(t *testing.T) {
	program, _, calls := objectstoretest.FakeAWS(t)
	first := someFiles(t, map[string]string{"a": "a"}, "a")
	var out bytes.Buffer
	if _, err := objectstore.Push(upload(program, first, true, false, &out)); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(calls)
	out.Reset()
	second := someFiles(t, map[string]string{"a": "a new a"}, "a")
	result, err := objectstore.Push(upload(program, second, true, true, &out))
	if err != nil || result.Uploaded != 1 || result.Deleted != 1 {
		t.Fatalf("the dry run counted %d to put and %d to delete, %v",
			result.Uploaded, result.Deleted, err)
	}
	said := out.String()
	if !strings.Contains(said, "would put a as media/a.") ||
		!strings.Contains(said, "would delete "+first[0].Key) ||
		!strings.Contains(said, "the catalog is not put") {
		t.Fatalf("the dry run said:\n%s", said)
	}
	if after, _ := os.ReadFile(calls); !bytes.Equal(before, after) {
		t.Fatal("a dry run put or deleted an object")
	}
}

func TestAStoreThatRefusesStopsThePushWithItsWordsAndPutsNoCatalog(t *testing.T) {
	program, objects, _ := objectstoretest.FakeAWS(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(program), "fail"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	files := someFiles(t, map[string]string{"a": "a"}, "a")
	var out bytes.Buffer
	_, err := objectstore.Push(upload(program, files, true, false, &out))
	if err == nil || !strings.Contains(err.Error(), "AccessDenied") {
		t.Fatalf("the error is %v, want the words of the store", err)
	}
	if _, err := os.Stat(filepath.Join(objects, "media/catalog.json")); err == nil {
		t.Fatal("the catalog was put although the store refused")
	}
}
