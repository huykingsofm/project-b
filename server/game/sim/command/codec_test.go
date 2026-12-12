package command_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/command/commandtest"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// aCharacter is a character of full health, as NewCharacter makes it.
func aCharacter(id state.CharacterID, name string) zonelayerstate.Character {
	character, err := zonelayerstate.NewCharacter(
		id, name, state.CharacterStats{MaxHealth: 100, WalkSpeedPerSecond: 250, Radius: 256},
	)
	if err != nil {
		panic(err)
	}
	return character
}

// characterWithSkills is a character that has been playing: it owns a skill that has been used.
func characterWithSkills() zonelayerstate.Character {
	character, err := zonelayerstate.NewCharacter(
		7, "Binh Nguyen", state.CharacterStats{MaxHealth: 100, WalkSpeedPerSecond: 250,
			Radius: 256})
	if err != nil {
		panic(err)
	}
	character.SetHealth(80)
	character.SetSkills(state.Skills{state.Skill{ID: action.NormalAttackSkillID}})
	return character
}

// examples has a command of every kind.
var examples = []sim.BaseCommand{
	command.WorldChatPrivateSendCommand{FromID: 10, ToID: 20, Text: "psst"},
	command.WorldPlayerCharacterCreateCommand{
		PlayerID: 1 << 40, Name: "An", GroupID: 7, LookID: 1, StartZone: 1,
	},
	command.WorldPlayerJoinCommand{PlayerID: 1 << 40, CharacterID: 3},
	command.ZoneCharacterEnterCommand{Character: characterWithSkills()},
	command.ZoneCharacterEnterCommand{
		Character: aCharacter(1, "An"),
	},
	command.ZoneChatSendCommand{FromID: 1, Text: "hello zone"},
	command.ZoneLayerCharacterMoveToCommand{CharacterID: 1, Points: []state.Vec{{X: 608, Y: 160}}},
	command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetCharacterID: 2, Seq: 9,
	},
	command.ZoneLayerCharacterSkillCastCommand{
		CharacterID: 1, SkillID: action.NormalAttackSkillID, TargetPoint: state.Vec{X: -5, Y: 9},
	},
	command.ZoneLayerCharacterAutoModeSetCommand{
		CharacterID: 1, On: true, TargetKinds: state.TargetMonsters | state.TargetOwnGroupPlayers,
		PickupGroups:        state.PickupSkillBooks | state.PickupUsable,
		SkipOwnedSkillBooks: true, ItemsFirst: true,
	},
	command.ZoneLayerChatSendCommand{FromID: 1, Text: "hello"},
	command.ZoneLayerCharacterExitToCommand{CharacterID: 1, ExitEntityID: anEntityID(9)},
	command.ZoneLayerCharacterItemPickupCommand{CharacterID: 2, ItemEntityID: anEntityID(1 << 40)},
	command.ZoneLayerCharacterShieldGrantCommand{CharacterID: 2, Duration: 100},
	command.ZoneLayerCharacterItemDeleteCommand{CharacterID: 2, InventoryItemID: 1 << 40},
	command.ZoneLayerCharacterItemSplitCommand{
		CharacterID: 2, InventoryItemID: 7, Count: 300, ToSlotIndex: 39,
	},
	command.ZoneLayerCharacterItemMoveCommand{CharacterID: 2, InventoryItemID: 7, ToSlotIndex: 3},
	command.ZoneLayerCharacterItemEquipCommand{CharacterID: 2, InventoryItemID: 1 << 40},
	command.ZoneLayerCharacterItemUnequipCommand{CharacterID: 2, SlotIndex: 7},
	command.ZoneLayerCharacterSkillLearnCommand{CharacterID: 2, InventoryItemID: 1 << 40},
	command.ZoneLayerCharacterSkillUnlearnCommand{CharacterID: 2, InventoryItemID: 1 << 40},
	command.ZoneLayerCharacterSkillSlotMoveCommand{
		CharacterID: 2, InventoryItemID: 9, ToSlotIndex: 5,
	},
	command.ZoneLayerCharacterUsableItemSlotSetCommand{CharacterID: 2, SlotIndex: 5, ItemID: 11},
	command.ZoneLayerCharacterItemUseCommand{CharacterID: 2, InventoryItemID: 1 << 40},
	command.ZoneLayerCharacterRunSetCommand{CharacterID: 2, Run: true, Seq: 9},
	command.ZoneLayerCharacterSeclusionSetCommand{CharacterID: 2, On: true},
	command.ZoneLayerCharacterSayCommand{CharacterID: 2, Kind: state.BubbleHurt, Variant: 70_000},
	command.ZoneLayerCharacterBreakthroughCommand{
		CharacterID: 2, Pills: []state.InventoryItemID{4, 4, 7},
	},
	command.ZoneLayerCharacterPotentialSpendCommand{
		CharacterID: 2, GroupName: "strength", Points: 4,
	},
	command.ZoneLayerCharacterPotentialResetCommand{CharacterID: 2},
	command.ZoneLayerCharactersRemoveCommand{CharacterIDs: []state.CharacterID{3, 1 << 40, 9}},
	command.ZoneLayerCharactersRemoveCommand{},
	command.WorldZoneAddCommand{Tiles: aMap()},
	command.ZoneZoneLayerCreateCommand{Capacity: 40, RegenEvery: 10},
	command.WorldClockSyncCommand{UnixMs: 1_800_000_000_000},
	command.ZoneClockSyncCommand{UnixMs: 1_800_000_000_001},
	command.ZoneLayerClockSyncCommand{UnixMs: 1_800_000_000_002},
	command.WorldHiddenAddCommand{},
	command.HiddenClockSyncCommand{UnixMs: 1_800_000_000_003},
	command.ZoneLayerCharacterHideCommand{CharacterID: 1 << 40},
	command.HiddenCharacterShowCommand{CharacterID: 1 << 40},
	command.HiddenCharacterRemoveCommand{CharacterID: 1 << 40},
	command.WorldZoneSpawnerAddCommand{
		ZoneID: 3,
		Place: state.SpawnerPlace{
			Species: state.SpeciesRabbit, Center: state.Vec{X: 3, Y: 4}, Radius: 5,
		},
	},
	command.WorldZoneExitAddCommand{
		FromZoneID: 6, Area: tilemap.AreaOf(tilemap.Cell{X: 12, Y: 0}, tilemap.Cell{X: 15, Y: 11}),
		ToZoneID: 5, Arrival: state.Vec{X: 3, Y: -4},
	},
}

// aMap is a map of 4 by 3 tiles with a wall.
func aMap() *tilemap.TileMap {
	tiles, err := tilemap.New(16, 12, state.Vec{X: 96, Y: 96}, tilemaptest.Block(8, 0, 4, 4))
	if err != nil {
		panic(err)
	}
	return tiles
}

// anEntityID is the ID of the entity that a zonelayer gave the number local.
func anEntityID(local uint64) state.EntityID {
	return state.EntityID(local)
}

func codecs(t testing.TB) *sim.Codecs {
	t.Helper()
	codecs := sim.NewCodecs()
	if err := command.Register(codecs); err != nil {
		t.Fatal(err)
	}
	return codecs
}

func TestEveryKindOfCommandComesBackAsItWasWritten(t *testing.T) {
	codecs := codecs(t)
	for _, example := range examples {
		var writer binary.Writer
		if err := sim.EncodeCommand(&writer, example); err != nil {
			t.Fatalf("%T: %v", example, err)
		}
		reader := binary.NewReader(writer.B)
		got, err := codecs.DecodeCommand(reader, 1)
		if err != nil || reader.Left() != 0 {
			t.Fatalf("%T: error %v, %d bytes left", example, err, reader.Left())
		}
		if !reflect.DeepEqual(got, example) {
			t.Fatalf("%T: got %+v, want %+v", example, got, example)
		}
	}
}

func TestTheSkillsOfACharacterComeBackInTheCommandThatCarriesIt(t *testing.T) {
	codecs := codecs(t)
	var writer binary.Writer
	if err := sim.EncodeCommand(
		&writer, command.ZoneCharacterEnterCommand{Character: characterWithSkills()},
	); err != nil {
		t.Fatal(err)
	}
	got, _ := codecs.DecodeCommand(binary.NewReader(writer.B), 1)
	character := got.(command.ZoneCharacterEnterCommand).Character
	if !reflect.DeepEqual(character.Skills(), characterWithSkills().Skills()) {
		t.Fatalf("skills %v, want %v", character.Skills(), characterWithSkills().Skills())
	}
}

func TestBytesThatAreCutOffAreAnErrorAndNeverAPanic(t *testing.T) {
	codecs := codecs(t)
	for _, example := range examples {
		var writer binary.Writer
		if err := sim.EncodeCommand(&writer, example); err != nil {
			t.Fatal(err)
		}
		for cut := 0; cut < len(writer.B); cut++ {
			if _, err := codecs.DecodeCommand(binary.NewReader(writer.B[:cut]), 1); err == nil {
				t.Fatalf("%T cut at %d of %d bytes was read", example, cut, len(writer.B))
			}
		}
	}
}

func TestACommandThatCannotBeWrittenIsRefusedAndWritesNothingAndAnUnknownOneIsRefusedOnRead(
	t *testing.T,
) {
	codecs := codecs(t)
	var writer binary.Writer
	writer.Uint8(0xee)
	if err := sim.EncodeCommand(&writer, commandtest.FailingCommand{}); err == nil {
		t.Fatal("a command whose Encode failed was written")
	}
	if err := sim.EncodeCommand(&writer, nil); !errors.Is(err, sim.ErrNoCodec) {
		t.Fatalf("nil: %v", err)
	}
	if len(writer.B) != 1 {
		t.Fatalf("%d bytes written by the commands that were refused, want none", len(writer.B)-1)
	}
	// a command whose ID is not in the register is written as it says, and refused when it is read
	var stranger binary.Writer
	if err := sim.EncodeCommand(&stranger, commandtest.StrangerCommand{}); err != nil {
		t.Fatal(err)
	}
	_, err := codecs.DecodeCommand(binary.NewReader(stranger.B), 1)
	if !errors.Is(err, sim.ErrUnknownCode) {
		t.Fatalf("a command that has no codec: %v", err)
	}
}

func TestANumberThatIsNotACommandOrTooLargeForASkillIsAnError(t *testing.T) {
	codecs := codecs(t)
	var first binary.Writer
	first.Uvarint(999)
	_, err := codecs.DecodeCommand(binary.NewReader(first.B), 1)
	if !errors.Is(err, sim.ErrUnknownCode) {
		t.Fatalf("an unknown command: %v", err)
	}
	var second binary.Writer
	second.Uvarint(2) // ZoneCharacterEnterCommand
	second.Uvarint(1)
	second.String("x")
	second.Uvarint(0) // no player
	second.Varint(1)  // the health
	second.Varint(1)  // the radius
	second.Varint(1)  // the speed
	second.Varint(1)  // the sight
	second.Uvarint(0) // no order
	for range 3 {     // the most health, the attack and the defense
		second.Varint(1)
	}
	second.Uvarint(1)     // one skill
	second.Uvarint(70000) // that is none
	second.Uvarint(0)     // no group
	second.Bool(false)    // that does not share
	second.Uvarint(0)     // a person
	second.Uvarint(0)     // no spawner
	second.Uvarint(0)     // no corpse
	new(state.AutoMode).Encode(&second)
	if _, err := codecs.DecodeCommand(binary.NewReader(second.B), 1); err == nil {
		t.Fatal("a skill that is none was read")
	}
	var writer binary.Writer
	writer.Uvarint(2)
	writer.Uvarint(1)
	writer.String("x")
	writer.Uvarint(0) // no player
	writer.Varint(1)
	writer.Varint(1)
	writer.Varint(1)
	writer.Varint(1)
	writer.Uvarint(1 << 60) // a count that the bytes cannot hold
	if _, err := codecs.DecodeCommand(binary.NewReader(writer.B), 1); err == nil {
		t.Fatal("a count of cooldowns that the bytes cannot hold was read")
	}
}

// commandTypes returns the names of the types that the files of the package give a Translate
// method: the commands.
func commandTypes(t *testing.T) []string {
	t.Helper()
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
	var names []string
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, declaration := range file.Decls {
				funcDecl, ok := declaration.(*ast.FuncDecl)
				if !ok || funcDecl.Recv == nil ||
					!strings.HasPrefix(funcDecl.Name.Name, "Translate") {
					continue
				}
				if id, ok := funcDecl.Recv.List[0].Type.(*ast.Ident); ok {
					names = append(names, id.Name)
				}
			}
		}
	}
	slices.Sort(names)
	return names
}

// registerSize is how many names the constant block of id.go declares.
func registerSize(t *testing.T) int {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "id.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	matched := 0
	for _, declaration := range file.Decls {
		if genDecl, ok := declaration.(*ast.GenDecl); ok && genDecl.Tok == token.CONST {
			for _, spec := range genDecl.Specs {
				matched += len(spec.(*ast.ValueSpec).Names)
			}
		}
	}
	return matched
}

// Every command of the package is in examples, so that the tests that go through the examples go
// through all of them.
func TestExamplesHaveACommandOfEveryKindAndTheRegisterAndTheDecodersAgree(t *testing.T) {
	codecs := codecs(t)
	declared := commandTypes(t)
	if len(declared) == 0 {
		t.Fatal("found no commands: the test does not look at the files")
	}
	var listed []string
	seen := map[sim.CommandID]reflect.Type{}
	for _, example := range examples {
		name := reflect.TypeOf(example).Name()
		if !slices.Contains(listed, name) {
			listed = append(listed, name)
		}
		if example.ID() == 0 {
			t.Errorf("%T has the ID 0", example)
		}
		if other, dup := seen[example.ID()]; dup && other != reflect.TypeOf(example) {
			t.Errorf("%v and %T have the ID %d", other, example, example.ID())
		}
		seen[example.ID()] = reflect.TypeOf(example)
		if !codecs.Commands.Has(example.ID()) {
			t.Errorf("%T has the ID %d, which has no decoder", example, example.ID())
		}
	}
	slices.Sort(listed)
	if !slices.Equal(declared, listed) {
		t.Fatalf(
			"the commands declared are\n%v\nand the ones in examples are\n%v", declared, listed,
		)
	}
	// the command of the coordinator engine is in every codecs and is not one of the game
	decoders := len(slices.DeleteFunc(
		slices.Clone(codecs.Commands.Numbers()),
		func(id sim.CommandID) bool {
			return id == sim.UpdateConfigCommandID || id == sim.CreateEngineCommandID ||
				id == sim.RetireEngineCommandID
		},
	))
	if registered := registerSize(t); registered != decoders || registered != len(declared) {
		t.Fatalf(
			"%d IDs in the register, %d decoders and %d commands: each command has an ID of its "+
				"own, and each ID a decoder",
			registered,
			decoders,
			len(declared),
		)
	}
}

func TestTheIDsOfTheCommandsAreFixedForTheFormatOfTheLog(t *testing.T) {
	// A number that changes breaks every log that was written: add commands at the end, never
	// renumber.
	if command.WorldChatPrivateSendCommandID != 1 || command.ZoneCharacterEnterCommandID != 2 ||
		command.ZoneLayerCharacterMoveToCommandID != 4 ||
		command.ZoneLayerCharacterShieldGrantCommandID != 9 ||
		command.WorldPlayerCharacterCreateCommandID != 13 {
		t.Fatal("the ID of a command changed")
	}
}

func TestAMoveToWhoseCountOfPointsIsMoreThanItsBytesCouldHoldIsAnErrorAndNeverAPanic(t *testing.T) {
	codecs := sim.NewCodecs()
	if err := command.Register(codecs); err != nil {
		t.Fatal(err)
	}
	var writer binary.Writer
	writer.Uvarint(uint64(command.ZoneLayerCharacterMoveToCommandID))
	writer.Uvarint(1)       // the character
	writer.Uvarint(1 << 40) // a count of points that the bytes cannot hold
	if _, err := codecs.DecodeCommand(binary.NewReader(writer.B), 1); err == nil {
		t.Fatal("a count of points that the bytes cannot hold was read")
	}
}
