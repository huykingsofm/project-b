// Command atlaspack makes the atlas of one form of a character from the rig that the designer
// hands over (a folder for each action, with its manifest.json and atlases), and writes it as a
// WebP file, running the program ffmpeg. It prints the entry of the art file that describes the
// atlas, for the author to copy there.
//
//	atlaspack -in clientdraft/assets/heo/heo-con-mau-05/rig2d \
//	    -out world/configs/character/monster/piglet.webp -id character/monster/piglet
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/huykingsofm/project-b/tools/atlaspack/pack"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "atlaspack:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("atlaspack", flag.ContinueOnError)
	folder := flags.String("in", "", "the folder of the rig, with a folder for each action")
	file := flags.String("out", "", "the WebP file written")
	id := flags.String("id", "", "the ID of the picture in the art file")
	listedUnder := flags.String("listed-under", "world/configs",
		"the folder that the image of the entry is named from")
	scale := flags.Float64("scale", 0.5, "how large a cell is drawn: the game size over the pixels")
	program := flags.String("ffmpeg", "ffmpeg", "the ffmpeg program, which encodes it")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *folder == "" || *file == "" || *id == "" {
		return fmt.Errorf("-in, -out and -id are needed")
	}
	atlas, err := pack.Make(*folder)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "atlaspack-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	sheet := filepath.Join(work, "atlas.png")
	written, err := os.Create(sheet)
	if err != nil {
		return err
	}
	if err := png.Encode(written, atlas.Image); err != nil {
		written.Close()
		return err
	}
	if err := written.Close(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*file), 0o755); err != nil {
		return err
	}
	encode := exec.Command(*program, "-hide_banner", "-loglevel", "error", "-y", "-i", sheet,
		"-c:v", "libwebp", "-quality", "90", "-compression_level", "6", *file)
	if output, err := encode.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg did not encode %s: %w: %s", *file, err, output)
	}
	relative, err := filepath.Rel(*listedUnder, *file)
	if err != nil {
		return err
	}
	return printEntry(out, *id, filepath.ToSlash(relative), *scale, atlas)
}

type clipEntry struct {
	Column          int     `json:"column"`
	Frames          int     `json:"frames"`
	FramesPerSecond float64 `json:"fps"`
	// Loop is left out for a clip that goes round, and false for one that plays once
	Loop *bool `json:"loop,omitempty"`
}

type atlasEntry struct {
	Cell     int                  `json:"cell"`
	Columns  int                  `json:"columns"`
	Baseline int                  `json:"baseline"`
	Top      int                  `json:"top"`
	Facings  int                  `json:"facings"`
	Scale    float64              `json:"scale"`
	Clips    map[string]clipEntry `json:"clips"`
}

type pictureEntry struct {
	ID    string     `json:"id"`
	Image string     `json:"image"`
	Atlas atlasEntry `json:"atlas"`
}

func printEntry(
	out io.Writer, id, image string, scale float64, atlas pack.Atlas,
) error {
	clips := map[string]clipEntry{}
	for name, column := range atlas.ClipColumns {
		entry := clipEntry{
			Column: column, Frames: atlas.ClipFrames[name],
			FramesPerSecond: math.Round(atlas.ClipFPS[name]*100) / 100,
		}
		if !atlas.ClipLoop[name] {
			once := false
			entry.Loop = &once
		}
		clips[name] = entry
	}
	entry := pictureEntry{ID: id, Image: image, Atlas: atlasEntry{
		Cell: atlas.Cell, Columns: atlas.Columns, Baseline: atlas.Baseline, Top: atlas.Top,
		Facings: pack.Facings,
		Scale:   scale, Clips: clips,
	}}
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, strings.TrimSpace(string(data)))
	return err
}
