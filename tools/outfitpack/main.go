// Command outfitpack makes the files of an outfit of a look for the world from the handover of the
// designer: the manifest of the game, and for each action the atlas of the body and the atlas with
// the sword drawn into it, as lossless WebP files, running the program ffmpeg.
//
//	go run ./tools/outfitpack -handover clientdraft/…/full/nam \
//	    -out world/configs/character/human/nam_1/luyen-khi
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/huykingsofm/project-b/tools/outfitpack/bake"
	"github.com/huykingsofm/project-b/tools/worldpush/worldart"
)

func main() {
	flags := flag.NewFlagSet("outfitpack", flag.ExitOnError)
	handover := flags.String("handover", "", "the folder of the handover, with its manifest.json")
	out := flags.String("out", "", "the folder of the outfit in the world")
	scale := flags.Float64("scale", 0.85, "how large the outfit is drawn")
	program := flags.String("ffmpeg", "ffmpeg", "the ffmpeg program, which encodes the WebP files")
	_ = flags.Parse(os.Args[1:])
	if *handover == "" || *out == "" {
		log.Fatal("outfitpack: -handover and -out are needed")
	}
	if err := run(*handover, *out, *scale, *program); err != nil {
		log.Fatalf("outfitpack: %v", err)
	}
}

func run(folder, out string, scale float64, program string) error {
	handover, err := bake.ReadHandover(filepath.Join(folder, "manifest.json"))
	if err != nil {
		return err
	}
	manifest, err := bake.GameManifest(handover, scale)
	if err != nil {
		return err
	}
	sword, err := readPNG(filepath.Join(folder, handover.Weapon.Atlas))
	if err != nil {
		return err
	}
	for _, name := range worldart.ActorRequiredActions {
		action := handover.Actions[name]
		body, err := readPNG(filepath.Join(folder, action.Atlas))
		if err != nil {
			return err
		}
		equipped, err := bake.Equipped(body, sword, handover, action)
		if err != nil {
			return fmt.Errorf("the action %q: %w", name, err)
		}
		for file, atlas := range map[string]*image.NRGBA{
			"atlas-body.webp": body, "atlas-equipped.webp": equipped,
		} {
			if err := writeWebP(program, atlas, filepath.Join(out, name, file)); err != nil {
				return err
			}
		}
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "manifest.json"), append(data, '\n'), 0o644)
}

func readPNG(file string) (*image.NRGBA, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	decoded, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	result := image.NewNRGBA(decoded.Bounds())
	draw.Draw(result, result.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
	return result, nil
}

func writeWebP(program string, atlas *image.NRGBA, file string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp("", "outfitpack-*.png")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	if err := png.Encode(temporary, atlas); err != nil {
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	output, err := exec.Command(program, "-y", "-loglevel", "error", "-i", temporary.Name(),
		"-c:v", "libwebp", "-lossless", "1", file).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg did not encode %s: %w: %s", file, err, output)
	}
	return nil
}
