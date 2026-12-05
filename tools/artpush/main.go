// Command artpush puts the pictures of the catalog of a world in an object store, in its folder of
// images, and the catalog after them (see plan/en/art-storage.md). The keys to the store are not
// read by it: they are in the profile of the `aws` program, outside the repository.
//
//	artpush -world W -base-url U            puts what the bucket has not, then the catalog
//	artpush -world W -base-url U -dry-run   says what it would put, and puts nothing
//	artpush -world W -base-url U -verify    reads the catalog and each picture, as a client does
//	artpush -world W -local D               writes the catalog of the pictures on the disk to D
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/tools/artpush/artstore"
	"github.com/huykingsofm/project-b/tools/artpush/worldart"
	"github.com/huykingsofm/project-b/tools/objectstore"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "artpush:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("artpush", flag.ContinueOnError)
	worldPath := flags.String("world", "", "the world file whose pictures are put in the store")
	baseURL := flags.String("base-url", "", "the address of the CDN in front of the bucket")
	bucket := flags.String("bucket", "project-b", "the bucket that the pictures go to")
	profile := flags.String("profile", "r2", "the profile of the aws program that has the keys")
	program := flags.String("aws", "aws", "the aws program")
	dryRun := flags.Bool("dry-run", false, "say what would be put, and put nothing")
	verify := flags.Bool("verify", false,
		"read the catalog and each picture instead of putting any")
	origin := flags.String("origin", "", "with -verify: the origin of the page, to check CORS for")
	local := flags.String("local", "", "write the catalog of the pictures on the disk to this "+
		"directory instead of using the store")
	localPrefix := flags.String("local-prefix", "/art/", "with -local: where the server of the "+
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
	art, err := worldart.Load(world)
	if err != nil {
		return err
	}
	if *local != "" {
		file, err := artstore.WriteLocal(art, *local, *localPrefix)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "the catalog of %d pictures is %s\n", len(art.Sources()), file)
		return nil
	}
	if *baseURL == "" {
		return fmt.Errorf("-base-url is needed")
	}
	if *verify {
		catalogURL := objectstore.StoreURL(*baseURL, artstore.CatalogKey)
		count, err := artstore.Verify(catalogURL, *origin, &http.Client{Timeout: 30 * time.Second})
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "the catalog and all %d pictures are at %s\n", count, *baseURL)
		return nil
	}
	_, err = artstore.Push(artstore.Options{
		Art: art, BaseURL: *baseURL,
		Store:  objectstore.Store{AWS: *program, Profile: *profile, Bucket: *bucket},
		DryRun: *dryRun, Out: out,
	})
	return err
}
