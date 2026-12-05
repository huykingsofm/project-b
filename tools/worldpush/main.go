// Command worldpush puts every medium of a world (the pictures, the songs and the sounds, the
// words, the fonts) in an object store, each in its folder with its catalog after its files (see
// plan/en/art-storage.md and plan/en/i18n.md). The keys to the store are not read by it: they are
// in the profile of the `aws` program, outside the repository.
//
//	worldpush -world W -base-url U            puts what the bucket has not, then each catalog
//	worldpush -world W -base-url U -dry-run   says what it would put and delete, and does nothing
//	worldpush -world W -base-url U -verify    reads each catalog and each file, as a client does
//	worldpush -world W -local D               writes the catalog of each medium on the disk to D
//	worldpush ... -media images,text          does it for these media only
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/tools/objectstore"
	"github.com/huykingsofm/project-b/tools/worldpush/medium"
	"github.com/huykingsofm/project-b/tools/worldpush/worldart"
	"github.com/huykingsofm/project-b/tools/worldpush/worldaudio"
	"github.com/huykingsofm/project-b/tools/worldpush/worldfont"
	"github.com/huykingsofm/project-b/tools/worldpush/worldtext"
)

// media are the media of a world, a row each: its name, which -media says it by, and how it is
// read from the world. A new medium (video) is a row.
var media = []mediumRow{
	{name: "images", load: func(world *worldfile.File) (medium.Medium, error) {
		art, err := worldart.Load(world)
		if err != nil {
			return nil, err
		}
		return art.Medium(), nil
	}},
	{name: "audio", load: func(world *worldfile.File) (medium.Medium, error) {
		audio, err := worldaudio.Load(world)
		if err != nil {
			return nil, err
		}
		return audio.Medium(), nil
	}},
	{name: "text", load: func(world *worldfile.File) (medium.Medium, error) {
		text, err := worldtext.Load(world)
		if err != nil {
			return nil, err
		}
		return text.Medium(), nil
	}},
	{name: "fonts", load: func(world *worldfile.File) (medium.Medium, error) {
		fonts, err := worldfont.Load(world)
		if err != nil {
			return nil, err
		}
		return fonts.Medium(), nil
	}},
}

// mediumRow is a medium of a world: its name and how it is read from the world.
type mediumRow struct {
	name string
	load func(world *worldfile.File) (medium.Medium, error)
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "worldpush:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("worldpush", flag.ContinueOnError)
	worldPath := flags.String("world", "", "the world file whose media are put in the store")
	baseURL := flags.String("base-url", "", "the address of the CDN in front of the bucket")
	bucket := flags.String("bucket", "project-b", "the bucket that the media go to")
	profile := flags.String("profile", "r2", "the profile of the aws program that has the keys")
	program := flags.String("aws", "aws", "the aws program")
	dryRun := flags.Bool("dry-run", false, "say what would be put and deleted, and do nothing")
	verify := flags.Bool("verify", false, "read each catalog and each file instead of putting any")
	origin := flags.String("origin", "", "with -verify: the origin of the page, to check CORS for")
	local := flags.String("local", "", "write the catalog of each medium on the disk under this "+
		"directory instead of using the store")
	localPrefix := flags.String("local-prefix", "/world/", "with -local: where the server of the "+
		"page serves the cwd of the world")
	only := flags.String("media", "", "the media to do, by their names and a comma between "+
		"them (images, audio, text, fonts); all of them when it is left out")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *worldPath == "" {
		return fmt.Errorf("-world is needed")
	}
	if *local == "" && *baseURL == "" {
		return fmt.Errorf("-base-url is needed")
	}
	rows, err := chosen(*only)
	if err != nil {
		return err
	}
	world, err := worldfile.Load(*worldPath)
	if err != nil {
		return err
	}
	store := objectstore.Store{AWS: *program, Profile: *profile, Bucket: *bucket}
	client := &http.Client{Timeout: 60 * time.Second}
	for _, row := range rows {
		m, err := row.load(world)
		if err != nil {
			return fmt.Errorf("%s: %w", row.name, err)
		}
		switch {
		case *local != "":
			file, err := medium.WriteLocal(m, *local, *localPrefix)
			if err != nil {
				return fmt.Errorf("%s: %w", row.name, err)
			}
			fmt.Fprintf(out, "%s: the catalog of %d files is %s\n",
				row.name, len(m.Sources()), file)
		case *verify:
			catalogURL := objectstore.StoreURL(*baseURL, medium.CatalogKey(m))
			count, err := medium.Verify(m, catalogURL, *origin, client)
			if err != nil {
				return fmt.Errorf("%s: %w", row.name, err)
			}
			fmt.Fprintf(out, "%s: the catalog and all %d files are at %s\n",
				row.name, count, *baseURL)
		default:
			fmt.Fprintf(out, "%s:\n", row.name)
			options := medium.Options{BaseURL: *baseURL, Store: store, DryRun: *dryRun, Out: out}
			if _, err := medium.Push(m, options); err != nil {
				return fmt.Errorf("%s: %w", row.name, err)
			}
		}
	}
	return nil
}

// chosen is the rows of the media that the names say, in the order of the table, and all of them
// for no name.
func chosen(names string) ([]mediumRow, error) {
	if names == "" {
		return media, nil
	}
	wanted := strings.Split(names, ",")
	var rows []mediumRow
	for _, name := range wanted {
		if !slices.ContainsFunc(media, func(row mediumRow) bool { return row.name == name }) {
			return nil, fmt.Errorf("-media names %q, which is no medium", name)
		}
	}
	for _, row := range media {
		if slices.Contains(wanted, row.name) {
			rows = append(rows, row)
		}
	}
	return rows, nil
}
