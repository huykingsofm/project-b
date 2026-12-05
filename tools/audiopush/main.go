// Command audiopush puts the songs and the sounds of the audio of a world in an object store, in
// its folder of audio, and the catalog after them, then deletes the songs that the catalog no
// longer names (see plan/en/art-storage.md). The keys to the store are not read by it: they are in
// the profile of the `aws` program, outside the repository.
//
//	audiopush -world W -base-url U            puts what the bucket has not, then the catalog
//	audiopush -world W -base-url U -dry-run   says what it would put and delete, and does nothing
//	audiopush -world W -base-url U -verify    reads the catalog and each file, as a client does
//	audiopush -world W -local D               writes the catalog of the files on the disk to D
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/tools/audiopush/audiofile"
	"github.com/huykingsofm/project-b/tools/audiopush/audiostore"
	"github.com/huykingsofm/project-b/tools/objectstore"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "audiopush:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("audiopush", flag.ContinueOnError)
	worldPath := flags.String("world", "", "the world file whose audio is put in the store")
	baseURL := flags.String("base-url", "", "the address of the CDN in front of the bucket")
	bucket := flags.String("bucket", "project-b", "the bucket that the audio goes to")
	profile := flags.String("profile", "r2", "the profile of the aws program that has the keys")
	program := flags.String("aws", "aws", "the aws program")
	dryRun := flags.Bool("dry-run", false, "say what would be put and deleted, and do nothing")
	verify := flags.Bool("verify", false, "read the catalog and each song instead of putting any")
	origin := flags.String("origin", "", "with -verify: the origin of the page, to check that "+
		"it may fetch the catalog")
	local := flags.String("local", "", "write the catalog of the audio on the disk to this "+
		"directory instead of using the store")
	localPrefix := flags.String("local-prefix", "/audio/", "with -local: where the server of the "+
		"page serves the cwd of the world")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *worldPath == "" {
		return fmt.Errorf("-world is needed")
	}
	world, err := worldfile.Load(*worldPath)
	if err != nil {
		return err
	}
	audio, err := audiofile.Load(world)
	if err != nil {
		return err
	}
	if *local != "" {
		file, err := audiostore.WriteLocal(audio, *local, *localPrefix)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "the catalog of %d songs and sounds is %s\n", len(audio.Sources()), file)
		return nil
	}
	if *baseURL == "" {
		return fmt.Errorf("-base-url is needed")
	}
	if *verify {
		catalogURL := objectstore.StoreURL(*baseURL, audiostore.CatalogKey)
		client := &http.Client{Timeout: 60 * time.Second}
		count, err := audiostore.Verify(catalogURL, *origin, client)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "the catalog and all %d songs and sounds are at %s\n", count, *baseURL)
		return nil
	}
	_, err = audiostore.Push(audiostore.Options{
		Audio: audio, BaseURL: *baseURL,
		Store:  objectstore.Store{AWS: *program, Profile: *profile, Bucket: *bucket},
		DryRun: *dryRun, Out: out,
	})
	return err
}
