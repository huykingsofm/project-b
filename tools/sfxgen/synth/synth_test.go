package synth_test

import (
	"bytes"
	"encoding/binary"
	"math"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/tools/sfxgen/synth"
)

func TestEverySoundIsShortSoftAndTheSameEachTime(t *testing.T) {
	named := map[string]bool{}
	for _, recipe := range synth.Recipes {
		if named[recipe.ID] {
			t.Fatalf("the sound %s is named twice", recipe.ID)
		}
		named[recipe.ID] = true
		samples := recipe.Render()
		if len(samples) == 0 || len(samples) > synth.SampleRate {
			t.Fatalf("the sound %s has %d samples, want some and at most a second", recipe.ID,
				len(samples))
		}
		loudest := 0.0
		for _, sample := range samples {
			if math.IsNaN(sample) || math.IsInf(sample, 0) {
				t.Fatalf("the sound %s has a sample that is not a number", recipe.ID)
			}
			loudest = math.Max(loudest, math.Abs(sample))
		}
		if math.Abs(loudest-recipe.Peak) > 1e-9 || recipe.Peak > 0.5 {
			t.Fatalf("the sound %s is as loud as %f, want its peak %f, at most a half",
				recipe.ID, loudest, recipe.Peak)
		}
		if samples[0] != 0 || samples[len(samples)-1] != 0 {
			t.Fatalf("the sound %s does not start and end in silence, so it clicks", recipe.ID)
		}
		if !slices.Equal(samples, recipe.Render()) {
			t.Fatalf("the sound %s is not the same the second time", recipe.ID)
		}
	}
}

func TestAStepIsSofterThanAHit(t *testing.T) {
	peaks := map[string]float64{}
	for _, recipe := range synth.Recipes {
		peaks[recipe.ID] = recipe.Peak
	}
	if peaks["step"] >= peaks["hit"] || peaks["step"] >= peaks["dragon-flight-hit"] {
		t.Fatalf("the peaks are %v: a step, heard all the time, is the softer", peaks)
	}
}

func TestAWaveIsTheHeaderThenTheSamplesInSixteenBits(t *testing.T) {
	var written bytes.Buffer
	if err := synth.WriteWAV(&written, []float64{0, 1, -1, 2}); err != nil {
		t.Fatal(err)
	}
	data := written.Bytes()
	if len(data) != 44+8 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" ||
		binary.LittleEndian.Uint32(data[24:28]) != synth.SampleRate ||
		binary.LittleEndian.Uint32(data[40:44]) != 8 {
		t.Fatalf("the wave is %v", data[:44])
	}
	samples := make([]int16, 4)
	if err := binary.Read(bytes.NewReader(data[44:]), binary.LittleEndian, samples); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(samples, []int16{0, math.MaxInt16, -math.MaxInt16, math.MaxInt16}) {
		t.Fatalf("the samples are %v, want each held from -1 to 1", samples)
	}
}
