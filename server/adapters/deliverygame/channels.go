package deliverygame

import (
	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// The kinds of channel of an engine. A new kind is added at the end, and a number is never changed
// or reused.
const (
	// publicChannelKind is for everyone who subscribes to the engine.
	publicChannelKind uint16 = iota + 1
	// characterChannelKind is for one character: its ID is a CharacterID.
	characterChannelKind
	// playerChannelKind is for one person: its ID is a PlayerID.
	playerChannelKind
	// cellChannelKind is for what is told of one cell of the grid of a zonelayer: its ID is the
	// cell, packed (state.CellRef.Pack). A connection subscribes to the cells its sight reaches.
	cellChannelKind
)

func publicChannelKey() delivery.ChannelKey { return delivery.ChannelKey{Kind: publicChannelKind} }

func characterChannelKey(id state.CharacterID) delivery.ChannelKey {
	return delivery.ChannelKey{Kind: characterChannelKind, ID: uint64(id)}
}

func playerChannelKey(id state.PlayerID) delivery.ChannelKey {
	return delivery.ChannelKey{Kind: playerChannelKind, ID: uint64(id)}
}

// CellChannelKey is the channel of a cell of the grid of a zonelayer.
func CellChannelKey(cell state.CellRef) delivery.ChannelKey {
	return delivery.ChannelKey{Kind: cellChannelKind, ID: cell.Pack()}
}

// cellChannelKeys are the channels of the cells, in the order of the cells.
func cellChannelKeys(cells []state.CellRef) []delivery.ChannelKey {
	keys := make([]delivery.ChannelKey, 0, len(cells))
	for _, cell := range cells {
		keys = append(keys, CellChannelKey(cell))
	}
	return keys
}
