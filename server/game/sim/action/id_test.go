package action_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
)

// anActionOfEachKind has an action of every kind of the package.
func anActionOfEachKind() []sim.BaseAction {
	return []sim.BaseAction{
		action.WorldChatPrivateSendAction{},
		action.ZoneChatSendAction{}, action.ZoneCharacterEnterAction{},
		action.ZoneLayerChatSendAction{}, action.ZoneLayerCharacterEnterAction{},
		action.ZoneLayerCharacterMoveToAction{}, action.ZoneLayerCharacterMoveToReplaceAction{},
		action.ZoneLayerCharacterSkillCastAction{SkillID: action.NormalAttackSkillID},
		action.ZoneLayerCharacterNormalAttackTriggerAction{},
		action.ZoneLayerCharacterDamageAction{},
		action.ZoneLayerCharacterShieldGrantAction{},
		action.ZoneLayerCharacterRegenAction{}, action.ZoneLayerCharacterExitToAction{},
		action.ZoneLayerCharacterItemPickupAction{},
		action.ZoneLayerItemEntityAddAction{}, action.ZoneLayerItemEntityRemoveAction{},
		action.WorldZoneAddAction{}, action.ZoneZoneLayerCreateAction{},
		action.ZoneLayerPopulateAction{}, action.ZoneLayerSpawnersRequestAction{},
		action.ZoneSpawnersSendAction{},
		action.ZoneExitAddAction{}, action.WorldZoneExitAddAction{},
		action.ZoneLayerCharactersRemoveAction{}, action.WorldCharacterForgetAction{},
		action.WorldPlayerCharacterCreateAction{}, action.WorldCharacterCreateAction{},
		action.ZoneLayerCharacterAutoModeRunAction{}, action.ZoneLayerCharacterAutoModeSetAction{},
		action.ZoneLayerSpawnerAddAction{},
		action.WorldZoneSpawnerAddAction{}, action.ZoneSpawnerAddAction{},
		action.ZoneLayerSpawnerSpawnAction{}, action.ZoneLayerCorpseEntityRemoveAction{},
		action.ZoneLayerCharacterItemDeleteAction{}, action.ZoneLayerCharacterItemSplitAction{},
		action.ZoneLayerCharacterItemMoveAction{}, action.ZoneLayerCharacterLootDropAction{},
		action.ZoneLayerCharacterItemEquipAction{}, action.ZoneLayerCharacterItemUnequipAction{},
		action.ZoneLayerCharacterModifierExpireAction{},
		action.ZoneLayerCharacterSkillLearnAction{}, action.ZoneLayerCharacterSkillUnlearnAction{},
		action.ZoneLayerCharacterSkillSlotMoveAction{},
		action.ZoneLayerCharacterUsableItemSlotSetAction{},
		action.ZoneLayerCharacterItemUseAction{},
		action.ZoneLayerCharacterDragonFlightTriggerAction{},
		action.ZoneLayerSkillEntityDragonFlightMoveAction{},
		action.ZoneLayerCharacterDragonFlightChargeExpireAction{},
		action.WorldClockSyncAction{}, action.ZoneClockSyncAction{},
		action.ZoneLayerClockSyncAction{}, action.ZoneLayerCharacterCorpseLayAction{},
		action.WorldHiddenAddAction{}, action.HiddenClockSyncAction{},
		action.ZoneLayerCharacterHideAction{}, action.HiddenCharacterAddAction{},
		action.HiddenCharacterShowAction{}, action.WorldPlayerJoinAction{},
		action.HiddenCharacterRemoveAction{}, action.ZoneLayerCharacterHitTakenAction{},
		action.ZoneLayerCharacterRunSetAction{},
		action.ZoneLayerCharacterKillRewardGrantAction{},
		action.ZoneSpiritualQiShareAction{},
		action.ZoneSpiritualQiDemandRecordAction{},
		action.ZoneLayerSpiritualQiDemandSendAction{},
		action.ZoneLayerSpiritualQiGrantShareAction{},
		action.ZoneLayerCharacterSeclusionSetAction{},
		action.ZoneLayerCharacterPotentialSpendAction{},
		action.ZoneLayerCharacterPotentialResetAction{},
		action.ZoneLayerCharacterRespawnAction{},
		action.ZoneLayerCharacterBreakthroughAction{},
		action.ZoneLayerCharacterDeadBodyHideAction{},
		action.ZoneLayerCharacterSayAction{},
		action.ZoneLayerTownsfolkWalkAction{},
	}
}

// registerSize is how many names the constant block of a file declares, and the numbers, from 1,
// of the ones that are retired (the blank name), which no action has.
func registerSize(t *testing.T, file string) (int, []sim.ActionID) {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	matched := 0
	var retired []sim.ActionID
	for _, declaration := range parsed.Decls {
		if genDecl, ok := declaration.(*ast.GenDecl); ok && genDecl.Tok == token.CONST {
			for _, spec := range genDecl.Specs {
				for _, name := range spec.(*ast.ValueSpec).Names {
					matched++
					if name.Name == "_" {
						retired = append(retired, sim.ActionID(matched))
					}
				}
			}
		}
	}
	return matched, retired
}

func TestEveryActionReturnsItsOwnIDFromTheRegisterAndEveryNumberOfItIsUsed(t *testing.T) {
	var got []sim.ActionID
	for _, action := range anActionOfEachKind() {
		got = append(got, action.ID())
	}
	slices.Sort(got)
	registered, retired := registerSize(t, "id.go")
	var want []sim.ActionID
	for id := range sim.ActionID(registered) {
		if !slices.Contains(retired, id+1) {
			want = append(want, id+1)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the IDs of the actions are %v, want %v: each number of the register that is "+
			"not retired is the ID of one action", got, want)
	}
}

func TestTheNumbersOfTheIDsAreFixedForTheFormatOfTheLog(t *testing.T) {
	// A number that changes breaks every log that was written: add at the end, never renumber.
	if action.WorldChatPrivateSendActionID != 1 || action.ZoneLayerCharacterMoveToActionID != 6 ||
		action.ZoneLayerItemEntityRemoveActionID != 14 || action.WorldZoneAddActionID != 15 ||
		action.ZoneLayerPopulateActionID != 23 || action.WorldZoneExitAddActionID != 17 ||
		action.WorldPlayerCharacterCreateActionID != 20 ||
		action.ZoneLayerCharacterLootDropActionID != 39 {
		t.Fatal("the number of an action ID changed")
	}
}
