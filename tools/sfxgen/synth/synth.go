// Package synth makes the sound effects of the game from a recipe each: short waves of noise and
// tones, shaped by filters and envelopes, all soft, so that many at once stay calm. A recipe is
// code, and the same recipe always gives the same samples: its noise has a fixed seed.
package synth

import (
	"encoding/binary"
	"io"
	"math"
	"math/rand/v2"
)

// SampleRate is how many samples a second a sound has.
const SampleRate = 48_000

// edgeFadeSeconds is how long the start and the end of a sound are faded, so it never clicks.
const edgeFadeSeconds = 0.004

// Recipes are every sound effect, by its ID: what each makes and how loud its loudest sample is,
// from 0 to 1. The ones heard most often (a step) are the softest.
var Recipes = []Recipe{
	{ID: "step", Peak: 0.22, make: step},
	{ID: "swing", Peak: 0.32, make: swing},
	{ID: "hit", Peak: 0.42, make: hit},
	{ID: "death", Peak: 0.38, make: death},
	{ID: "pickup", Peak: 0.28, make: pickup},
	{ID: "item-land", Peak: 0.2, make: itemLand},
	{ID: "dragon-flight-cast", Peak: 0.42, make: dragonFlightCast},
	{ID: "dragon-flight-hit", Peak: 0.45, make: dragonFlightHit},
	{ID: "drink", Peak: 0.28, make: drink},
	{ID: "ui-open", Peak: 0.18, make: func(*rand.Rand) []float64 { return uiGlide(660, 990) }},
	{ID: "ui-close", Peak: 0.18, make: func(*rand.Rand) []float64 { return uiGlide(990, 660) }},
}

// WriteWAV writes the samples as a WAV file of one channel of 16 bits at SampleRate.
func WriteWAV(writer io.Writer, samples []float64) error {
	dataBytes := uint32(len(samples) * 2)
	header := []any{
		[4]byte{'R', 'I', 'F', 'F'}, 36 + dataBytes, [4]byte{'W', 'A', 'V', 'E'},
		[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(1), uint32(SampleRate),
		uint32(SampleRate * 2), uint16(2), uint16(16),
		[4]byte{'d', 'a', 't', 'a'}, dataBytes,
	}
	for _, field := range header {
		if err := binary.Write(writer, binary.LittleEndian, field); err != nil {
			return err
		}
	}
	pcm := make([]int16, len(samples))
	for index, sample := range samples {
		pcm[index] = int16(math.Round(math.Max(-1, math.Min(1, sample)) * math.MaxInt16))
	}
	return binary.Write(writer, binary.LittleEndian, pcm)
}

// Recipe is how a sound effect is made.
type Recipe struct {
	// ID is the name of the sound, which the file of the audio of a world names it by.
	ID string
	// Peak is how loud the loudest sample is, from 0 to 1.
	Peak float64

	make func(noise *rand.Rand) []float64
}

// Render makes the samples of the sound: always the same ones, faded in and out at the edges and
// scaled so that the loudest is Peak.
func (recipe Recipe) Render() []float64 {
	var seed uint64
	for _, letter := range recipe.ID {
		seed = seed*31 + uint64(letter)
	}
	samples := recipe.make(rand.New(rand.NewPCG(seed, seed)))
	fade := int(edgeFadeSeconds * SampleRate)
	for index := range samples {
		fromEdge := min(index, len(samples)-1-index)
		if fromEdge < fade {
			samples[index] *= float64(fromEdge) / float64(fade)
		}
	}
	loudest := 0.0
	for _, sample := range samples {
		loudest = math.Max(loudest, math.Abs(sample))
	}
	if loudest == 0 {
		return samples
	}
	for index := range samples {
		samples[index] *= recipe.Peak / loudest
	}
	return samples
}

// voice is what a recipe keeps from one sample to the next: where its filters and its tone are.
type voice struct {
	lowpassed     [2]float64
	lowpassIndex  int
	low, band     float64
	phase         float64
	sampleSeconds float64
}

// lowpass lets through what is under the cutoff; a recipe may call it twice for each sample, and
// each call has its own memory.
func (state *voice) lowpass(sample, cutoffHz float64) float64 {
	index := state.lowpassIndex % len(state.lowpassed)
	state.lowpassIndex++
	share := 1 - math.Exp(-2*math.Pi*cutoffHz*state.sampleSeconds)
	state.lowpassed[index] += share * (sample - state.lowpassed[index])
	return state.lowpassed[index]
}

// bandpass lets through what is near the middle, more narrowly as damping is smaller.
func (state *voice) bandpass(sample, middleHz, damping float64) float64 {
	tune := 2 * math.Sin(math.Pi*math.Min(middleHz*state.sampleSeconds, 0.25))
	state.low += tune * state.band
	high := sample - state.low - damping*state.band
	state.band += tune * high
	return state.band
}

// sine is a tone whose pitch may change from one sample to the next.
func (state *voice) sine(pitchHz float64) float64 {
	state.phase += 2 * math.Pi * pitchHz * state.sampleSeconds
	return math.Sin(state.phase)
}

// each makes a sound of the length, in seconds, a sample at a time.
func each(lengthSeconds float64, sample func(seconds float64, state *voice) float64) []float64 {
	samples := make([]float64, int(lengthSeconds*SampleRate))
	state := &voice{sampleSeconds: 1.0 / SampleRate}
	for index := range samples {
		state.lowpassIndex = 0
		samples[index] = sample(float64(index)*state.sampleSeconds, state)
	}
	return samples
}

// white is a sample of noise, from -1 to 1.
func white(noise *rand.Rand) float64 { return noise.Float64()*2 - 1 }

// pluck is an envelope that rises in attack seconds and then dies away, by e every decay seconds.
func pluck(seconds, attack, decay float64) float64 {
	if seconds < attack {
		return seconds / attack
	}
	return math.Exp(-(seconds - attack) / decay)
}

// glide is a pitch that slides from one to the other over the length, in seconds, and then stays.
func glide(fromHz, toHz, seconds, lengthSeconds float64) float64 {
	return fromHz * math.Pow(toHz/fromHz, math.Min(seconds/lengthSeconds, 1))
}

// bell is a tone with a soft overtone, at the time since it was struck.
func bell(pitchHz, seconds float64) float64 {
	return math.Sin(2*math.Pi*pitchHz*seconds) + 0.25*math.Sin(2*math.Pi*2*pitchHz*seconds)
}

// step is a soft footfall: a low thump of noise, muffled.
func step(noise *rand.Rand) []float64 {
	return each(0.11, func(seconds float64, state *voice) float64 {
		thump := state.lowpass(state.lowpass(white(noise), 900), 900)
		tone := math.Sin(2*math.Pi*90*seconds) * 0.4
		return (thump*3 + tone) * pluck(seconds, 0.003, 0.025)
	})
}

// swing is the whoosh of a weapon: noise through a band that rises and falls.
func swing(noise *rand.Rand) []float64 {
	const length = 0.2
	return each(length, func(seconds float64, state *voice) float64 {
		middle := math.Sin(math.Pi * seconds / length)
		return state.bandpass(white(noise), 400+1800*middle, 1.2) * middle * middle
	})
}

// hit is a blow that lands: a tone that drops fast, with a short click of noise.
func hit(noise *rand.Rand) []float64 {
	return each(0.16, func(seconds float64, state *voice) float64 {
		tone := state.sine(glide(160, 55, seconds, 0.12)) * pluck(seconds, 0.002, 0.04)
		click := state.lowpass(white(noise), 2500) * pluck(seconds, 0.001, 0.008)
		return tone + click*0.5
	})
}

// death is a body that falls: a falling tone and a dull thud.
func death(noise *rand.Rand) []float64 {
	return each(0.45, func(seconds float64, state *voice) float64 {
		tone := state.sine(glide(260, 90, seconds, 0.4)) * pluck(seconds, 0.005, 0.15) * 0.6
		thud := state.lowpass(state.lowpass(white(noise), 400), 400) * pluck(seconds, 0.002, 0.06)
		return tone + thud*4
	})
}

// pickup is two bright notes, one after the other.
func pickup(*rand.Rand) []float64 {
	return each(0.22, func(seconds float64, state *voice) float64 {
		first := bell(880, seconds) * pluck(seconds, 0.003, 0.05)
		second := 0.0
		if seconds >= 0.07 {
			second = bell(1320, seconds-0.07) * pluck(seconds-0.07, 0.003, 0.05)
		}
		return first + second
	})
}

// itemLand is a small tap of something that falls on the ground.
func itemLand(noise *rand.Rand) []float64 {
	return each(0.07, func(seconds float64, state *voice) float64 {
		tone := math.Sin(2*math.Pi*520*seconds) * pluck(seconds, 0.001, 0.012)
		tap := state.bandpass(white(noise), 2500, 1.5) * pluck(seconds, 0.001, 0.005)
		return tone + tap*0.4
	})
}

// dragonFlightCast is a rush that rises, over a low hum that wavers.
func dragonFlightCast(noise *rand.Rand) []float64 {
	const length = 0.55
	return each(length, func(seconds float64, state *voice) float64 {
		shape := math.Sin(math.Pi * seconds / length)
		rush := state.bandpass(white(noise), 300+1300*seconds/length, 0.8)
		hum := math.Sin(2 * math.Pi * (110*seconds + 8/(2*math.Pi*6)*math.Sin(2*math.Pi*6*seconds)))
		return (rush + hum*0.4) * shape
	})
}

// dragonFlightHit is a burst that dies down, darker as it goes, over a low boom.
func dragonFlightHit(noise *rand.Rand) []float64 {
	const length = 0.4
	return each(length, func(seconds float64, state *voice) float64 {
		burst := state.lowpass(white(noise), 3000-2700*seconds/length) *
			pluck(seconds, 0.002, 0.09)
		boom := state.sine(glide(80, 50, seconds, length)) * pluck(seconds, 0.003, 0.12)
		return burst*2 + boom*0.7
	})
}

// drink is three small bubbles, each a tone that rises.
func drink(*rand.Rand) []float64 {
	return each(0.32, func(seconds float64, state *voice) float64 {
		sum := 0.0
		for _, start := range []float64{0, 0.1, 0.2} {
			if seconds < start {
				continue
			}
			since := seconds - start
			pitch := 300 + 300*math.Min(since/0.04, 1)
			sum += math.Sin(2*math.Pi*pitch*since) * pluck(since, 0.002, 0.015)
		}
		return sum
	})
}

// uiGlide is a soft tone that slides from one pitch to the other: a panel that opens or closes.
func uiGlide(fromHz, toHz float64) []float64 {
	return each(0.09, func(seconds float64, state *voice) float64 {
		return state.sine(glide(fromHz, toHz, seconds, 0.06)) * pluck(seconds, 0.004, 0.03)
	})
}
