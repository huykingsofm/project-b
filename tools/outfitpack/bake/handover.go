// Package bake makes the files of an outfit of a look for the game from the handover of the
// designer: the sword, which the handover tells as a socket, an angle and a layer for each frame,
// is drawn into the atlas of each action, and the manifest is written as the game reads it.
package bake

import (
	"encoding/json"
	"fmt"
	"os"
)

// Handover is the manifest of the designer for an outfit of a character.
type Handover struct {
	Cell           [2]int                    `json:"cell"`
	Anchor         [2]int                    `json:"anchor"`
	StandingHeight int                       `json:"standingHeight"`
	Directions     []HandoverDirection       `json:"directions"`
	Actions        map[string]HandoverAction `json:"actions"`
	Weapon         HandoverWeapon            `json:"weapon"`
}

// HandoverDirection is a heading of the atlases: the row of its cells.
type HandoverDirection struct {
	ID  string `json:"id"`
	Row int    `json:"row"`
}

// HandoverAction is an action of the handover. The sockets, the angles and the lines are indexed by
// the row of a heading and then by the frame.
type HandoverAction struct {
	Atlas            string         `json:"atlas"`
	Frames           int            `json:"frames"`
	DurationsMs      []int          `json:"durationsMs"`
	Loop             bool           `json:"loop"`
	HoldLastFrame    bool           `json:"holdLastFrame"`
	DistancePerCycle float64        `json:"distancePerCycle"`
	ImpactFrame      *int           `json:"impactFrame"`
	Sockets          [][][2]float64 `json:"sockets"`
	SocketAngles     [][]float64    `json:"socketAngles"`
	// WeaponOcclusionY is the line, in pixels of the cell, under which a sword that is over the
	// body is in front of it and over which it is behind it.
	WeaponOcclusionY [][]float64 `json:"weaponOcclusionY"`
}

// HandoverWeapon is the sword: its atlas (a cell for each row of a heading), the point of a cell
// that is put on the socket, and the layer of each heading, `behind-body` or `over-body`.
type HandoverWeapon struct {
	Atlas  string     `json:"atlas"`
	Cell   [2]int     `json:"cell"`
	Pivot  [2]float64 `json:"pivot"`
	Layers []string   `json:"layers"`
}

// ReadHandover reads the manifest of the designer.
func ReadHandover(file string) (Handover, error) {
	var handover Handover
	data, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(data, &handover)
	}
	if err != nil {
		return Handover{}, fmt.Errorf("the manifest %s: %w", file, err)
	}
	return handover, nil
}
