// Command sfxgen makes the sound effects of the game from the recipes of the package synth, and
// writes each as an Ogg file of Opus in a directory, the folder of the sounds in the cwd of a
// world, which Git does not track. It runs the program ffmpeg to encode them. It prints the sounds
// as the file of the audio of a world lists them, for the author to copy there.
//
//	sfxgen -out .world/configs/sound
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/huykingsofm/project-b/tools/sfxgen/synth"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sfxgen:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("sfxgen", flag.ContinueOnError)
	directory := flags.String("out", ".world/configs/sound",
		"the directory the sounds are written to")
	program := flags.String("ffmpeg", "ffmpeg", "the ffmpeg program, which encodes them")
	listed := flags.String("listed-under", "sound", "the path of the directory, counted from the "+
		"cwd of the world, that the printed list names the files under")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if err := os.MkdirAll(*directory, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "sfxgen-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	type listedSound struct {
		ID   string `json:"id"`
		File string `json:"file"`
	}
	var sounds []listedSound
	for _, recipe := range synth.Recipes {
		wave := filepath.Join(work, recipe.ID+".wav")
		if err := writeWave(wave, recipe.Render()); err != nil {
			return err
		}
		encoded := filepath.Join(*directory, recipe.ID+".ogg")
		encode := exec.Command(*program, "-hide_banner", "-loglevel", "error", "-y", "-i", wave,
			"-c:a", "libopus", "-b:a", "64k", encoded)
		if output, err := encode.CombinedOutput(); err != nil {
			return fmt.Errorf("ffmpeg did not encode %s: %w: %s", recipe.ID, err, output)
		}
		sounds = append(sounds, listedSound{
			ID: recipe.ID, File: *listed + "/" + recipe.ID + ".ogg",
		})
	}
	list, err := json.MarshalIndent(map[string]any{"sounds": sounds}, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%d sounds are in %s:\n%s\n", len(sounds), *directory, list)
	return nil
}

// writeWave writes the samples to the file as a WAV.
func writeWave(file string, samples []float64) error {
	created, err := os.Create(file)
	if err != nil {
		return err
	}
	if err := synth.WriteWAV(created, samples); err != nil {
		created.Close()
		return fmt.Errorf("the wave of %s is not written: %w", file, err)
	}
	return created.Close()
}
