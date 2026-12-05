package action

import (
	"strconv"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// itemUse is what an item that is used does to the character that uses it, with the numbers of
// `item.<name>.*`; the item is already taken off its stack. A kind of item that is used names its
// own in item_table.go (R0).
type itemUse func(
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, name string,
	configuration config.ReadOnlySnapshot,
)

// healCharacter gives the character `item.<name>.heal` health, up to its most.
func healCharacter(
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID, name string,
	configuration config.ReadOnlySnapshot,
) {
	heal := config.Lazy(configuration, "item."+name+".heal", parseHealth, 0)
	if body, found := zoneLayerState.CharacterEntityByCharacterID(characterID); found {
		zoneLayerState.HealEntity(body.ID(), heal)
	}
}

// parseHealth reads an amount of health from the configuration, from 0 to the largest health.
func parseHealth(text string) (int32, error) {
	health, err := strconv.ParseInt(text, 10, 32)
	if err == nil && health < 0 {
		return 0, strconv.ErrRange
	}
	return int32(health), err
}
