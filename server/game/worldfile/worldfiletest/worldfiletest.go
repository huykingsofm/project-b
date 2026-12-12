// Package worldfiletest writes the files of a world for tests.
package worldfiletest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/worldfile"
)

// mediaFiles are the files of the media that the world file names when the files hold one, each by
// the key of the world file that names it.
var mediaFiles = []struct{ key, file string }{
	{"art", "art.json"}, {"audio", "audio.json"}, {"text", "text.json"}, {"fonts", "fonts.json"},
	{"worldMap", "world-map.json"},
}

// Write writes the files of a world to a directory and returns the path of its world file: the
// world file with the config of the world file at configFrom, the zones and the tunnels, and the
// files that it points to, given by name and content and counted from its cwd. The world file
// points to "entities.json", and to the file of each medium that the files have ("art.json",
// "audio.json", "text.json", "fonts.json", "world-map.json"). The entries named "spawners" and
// "townsfolk" are not files: they are the lists of spawners and of townsfolk of the world file
// (none when they are left out).
func Write(
	t testing.TB, configFrom string, zones string, tunnels string, files map[string]string,
) string {
	t.Helper()
	from, err := worldfile.Load(configFrom)
	if err != nil {
		t.Fatal(err)
	}
	config, err := json.Marshal(from.Config)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	spawners, hasSpawners := files["spawners"]
	if !hasSpawners {
		spawners = `[]`
	}
	townsfolk, hasTownsfolk := files["townsfolk"]
	if !hasTownsfolk {
		townsfolk = `[]`
	}
	var media strings.Builder
	for _, medium := range mediaFiles {
		if _, has := files[medium.file]; has {
			media.WriteString(`"` + medium.key + `": "` + medium.file + `", `)
		}
	}
	world := `{"cwd": "files", "config": ` + string(config) + `, "tickMs": 50,
		"entities": "entities.json", ` + media.String() + ` "zones": ` + zones + `,
		"tunnels": ` + tunnels + `, "spawners": ` + spawners + `, "townsfolk": ` + townsfolk + `}`
	for name, content := range files {
		if name == "spawners" || name == "townsfolk" {
			continue
		}
		path := filepath.Join(dir, "files", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	worldPath := filepath.Join(dir, "world.json")
	if err := os.WriteFile(worldPath, []byte(world), 0o600); err != nil {
		t.Fatal(err)
	}
	return worldPath
}
