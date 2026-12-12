package action_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/testing/aliasing"
)

// allActions has a value of every action of the package, for the tests that look at all of them.
var allActions = []any{
	action.WorldChatPrivateSendAction{},
	action.ZoneChatSendAction{}, action.ZoneCharacterEnterAction{},
	action.ZoneLayerChatSendAction{}, action.ZoneLayerCharacterEnterAction{},
	action.ZoneLayerCharacterMoveToAction{}, action.ZoneLayerCharacterMoveToReplaceAction{},
	action.ZoneLayerCharacterSkillCastAction{
		SkillID: action.NormalAttackSkillID,
	}, action.ZoneLayerCharacterNormalAttackTriggerAction{},
	action.ZoneLayerCharacterDamageAction{},
	action.ZoneLayerCharacterShieldGrantAction{},
	action.ZoneLayerCharacterRegenAction{}, action.ZoneLayerCharacterExitToAction{},
	action.ZoneLayerCharacterItemPickupAction{},
	action.ZoneLayerItemEntityAddAction{}, action.ZoneLayerItemEntityRemoveAction{},
	action.WorldZoneAddAction{}, action.ZoneZoneLayerCreateAction{},
	action.ZoneLayerPopulateAction{}, action.ZoneLayerSpawnersRequestAction{},
	action.ZoneSpawnersSendAction{}, action.ZoneExitAddAction{}, action.WorldZoneExitAddAction{},
	action.ZoneLayerCharactersRemoveAction{}, action.WorldCharacterForgetAction{},
	action.WorldPlayerCharacterCreateAction{}, action.WorldCharacterCreateAction{},
	action.ZoneLayerCharacterAutoModeRunAction{}, action.ZoneLayerCharacterAutoModeSetAction{},
	action.ZoneLayerSpawnerAddAction{},
	action.WorldZoneSpawnerAddAction{}, action.ZoneSpawnerAddAction{},
	action.ZoneLayerSpawnerSpawnAction{}, action.ZoneLayerCorpseEntityRemoveAction{},
	action.ZoneLayerCharacterItemDeleteAction{}, action.ZoneLayerCharacterItemSplitAction{},
	action.ZoneLayerCharacterItemMoveAction{}, action.ZoneLayerCharacterLootDropAction{},
	action.ZoneLayerCharacterItemEquipAction{}, action.ZoneLayerCharacterItemUnequipAction{},
	action.ZoneLayerCharacterModifierExpireAction{}, action.ZoneLayerCharacterSkillLearnAction{},
	action.ZoneLayerCharacterSkillUnlearnAction{}, action.ZoneLayerCharacterSkillSlotMoveAction{},
	action.ZoneLayerCharacterUsableItemSlotSetAction{}, action.ZoneLayerCharacterItemUseAction{},
	action.ZoneLayerCharacterDragonFlightTriggerAction{},
	action.ZoneLayerSkillEntityDragonFlightMoveAction{},
	action.ZoneLayerCharacterDragonFlightChargeExpireAction{},
	action.WorldClockSyncAction{}, action.ZoneClockSyncAction{}, action.ZoneLayerClockSyncAction{},
	action.ZoneLayerCharacterCorpseLayAction{},
	action.WorldHiddenAddAction{}, action.HiddenClockSyncAction{},
	action.ZoneLayerCharacterHideAction{}, action.ZoneLayerCharacterHitTakenAction{},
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
	action.HiddenCharacterAddAction{},
	action.HiddenCharacterShowAction{}, action.WorldPlayerJoinAction{},
	action.HiddenCharacterRemoveAction{},
}

func TestAllActionsListsEveryActionOfThePackage(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(
		fset,
		".",
		func(fileInfo fs.FileInfo) bool { return !strings.HasSuffix(fileInfo.Name(), "_test.go") },
		0,
	)
	if err != nil {
		t.Fatal(err)
	}
	var declared []string
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, declaration := range file.Decls {
				genDecl, ok := declaration.(*ast.GenDecl)
				if !ok || genDecl.Tok != token.TYPE {
					continue
				}
				for _, spec := range genDecl.Specs {
					typeSpec := spec.(*ast.TypeSpec)
					if _, ok := typeSpec.Type.(*ast.StructType); ok &&
						strings.HasSuffix(typeSpec.Name.Name, "Action") {
						declared = append(declared, typeSpec.Name.Name)
					}
				}
			}
		}
	}
	var listed []string
	for _, action := range allActions {
		listed = append(listed, reflect.TypeOf(action).Name())
	}
	slices.Sort(declared)
	slices.Sort(listed)
	if !slices.Equal(declared, listed) {
		t.Fatalf(
			"the actions declared are\n%v\nand the ones in allActions are\n%v", declared, listed,
		)
	}
}

// An action is made by one engine and may be put in a message for another, so what it holds is a
// value or a type with Clone, and whoever stores it in a state copies it (R13).
func TestEveryActionHoldsOnlyValuesOrTypesWithClone(t *testing.T) {
	rules := aliasing.Rules{
		Boundary: true, Interfaces: []reflect.Type{reflect.TypeFor[state.Skill]()},
	}
	for _, action := range allActions {
		if err := aliasing.CheckCloneable(reflect.TypeOf(action), rules); err != nil {
			t.Errorf("%T: %v", action, err)
		}
	}
}
