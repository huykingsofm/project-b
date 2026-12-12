// Package gatewaygame is what the gateway needs of this game: the claim of a player, and a message
// of a client turned into the command of the simulation for the character of that player. The
// character is never in the message: it is the one that the directory says the player plays, so a
// client cannot act as another.
package gatewaygame

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/sim"
	gamev1 "github.com/huykingsofm/project-b/proto/game/v1"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/gateway"
	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/shared/logging"
)

var _ gateway.World = (*World)(nil)

// the sums of every kind of target and every group of item that SetAuto may carry: a number above
// them has a bit that is no kind
const (
	autoTargetKindsMask = uint32(
		state.TargetOtherGroupPlayers | state.TargetMonsters | state.TargetOwnGroupPlayers,
	)
	autoPickupGroupsMask = uint32(
		state.PickupEquipment | state.PickupSkillBooks | state.PickupUsable | state.PickupMaterial,
	)
)

// Config is the limits of what a client may ask. A value that is zero takes the one in the
// comment.
type Config struct {
	// MaxMovePoints is how many points a move may go through at most (512): a way across the
	// whole map of world 1 is about 10,000 units, and the client puts a point every 64 units on
	// it, so that a character that begins a few steps off the way is brought back to it at once
	MaxMovePoints int
	// MaxNameLength is how many characters the name of a character has at most (24)
	MaxNameLength int
	// MaxTextBytes is how many bytes the text of a chat has at most (200)
	MaxTextBytes int
	// LookCount is how many looks a player chooses from, numbered from 1
	LookCount int
	// StartZones are the numbers of the zones, counted from 1, that a new character starts in
	StartZones []int
}

// Directory says who plays whom and where each character is; the directory of the delivery does.
type Directory interface {
	CharacterOfPlayer(id state.PlayerID) (state.CharacterID, bool)
	TagsOfCharacter(id state.CharacterID) state.Tags
}

// Accounts is what the gateway's game asks of the accounts: to forget the link of a player to a
// character that the world no longer knows. The one that starts the server joins it to the service
// of the accounts.
type Accounts interface {
	UnlinkCharacter(player auth.PlayerID) error
}

// CommandSender gives a command to an engine of the game, without waiting, and says false when the
// engine is not there or its queue of commands is full.
type CommandSender interface {
	SendToWorld(c sim.Command[*worldstate.State]) bool
	SendToZone(zone sim.StateID, c sim.Command[*zonestate.State]) bool
	SendToZoneLayer(zoneLayer sim.StateID, c sim.Command[*zonelayerstate.State]) bool
}

// World is the game as the gateway uses it.
type World struct {
	directory Directory
	commands  CommandSender
	accounts  Accounts
	config    Config
}

// New makes the world of the gateway: what a connection of a player holds, and the commands that
// its messages become.
func New(
	directory Directory, commands CommandSender, accounts Accounts, config Config,
) *World {
	if config.MaxMovePoints == 0 {
		config.MaxMovePoints = 512
	}
	if config.MaxNameLength == 0 {
		config.MaxNameLength = 24
	}
	if config.MaxTextBytes == 0 {
		config.MaxTextBytes = 200
	}
	return &World{directory: directory, commands: commands, accounts: accounts, config: config}
}

// ClaimsOf is the claim on the player: what it plays is found from the events of the game, not from
// a second claim.
func (world *World) ClaimsOf(player auth.PlayerID) []delivery.ClaimKey {
	return []delivery.ClaimKey{{Kind: state.PlayerClaimKind, ID: uint64(player)}}
}

// Command turns the bytes of a ClientMessage into the command of the simulation for the character
// of the player that the claims hold, and gives it to the engine that takes it. It returns why it
// did not, as a game.v1.RefusalReason, or RefusalAccepted.
func (world *World) Command(
	claims []delivery.ClaimKey, seq uint32, message []byte,
) gateway.RefusalCode {
	playerID, ok := playerOf(claims)
	if !ok {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE)
	}
	var clientMessage gamev1.ClientMessage
	if err := proto.Unmarshal(message, &clientMessage); err != nil {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE)
	}
	if create := clientMessage.GetCreateCharacter(); create != nil {
		return world.createCharacter(playerID, create)
	}
	if clientMessage.GetJoinWorld() != nil {
		return world.joinWorld(playerID)
	}
	characterID, tags, ok := world.whereIs(playerID)
	if !ok {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_NOT_IN_WORLD)
	}
	switch body := clientMessage.GetBody().(type) {
	case *gamev1.ClientMessage_MoveTo:
		return world.moveTo(characterID, tags, seq, body.MoveTo)
	case *gamev1.ClientMessage_CastSkill:
		return world.sendToZoneLayer(tags, castSkillCommandOf(characterID, seq, body.CastSkill))
	case *gamev1.ClientMessage_PickUp:
		return world.sendToZoneLayer(tags, command.ZoneLayerCharacterItemPickupCommand{
			CharacterID: characterID, ItemEntityID: state.EntityID(body.PickUp.GetItemEntityId()),
		})
	case *gamev1.ClientMessage_TakeExit:
		return world.sendToZoneLayer(tags, command.ZoneLayerCharacterExitToCommand{
			CharacterID: characterID, ExitEntityID: state.EntityID(body.TakeExit.GetExitEntityId()),
		})
	case *gamev1.ClientMessage_Chat:
		return world.chat(characterID, tags, body.Chat)
	case *gamev1.ClientMessage_SetRun:
		return world.sendToZoneLayer(tags, command.ZoneLayerCharacterRunSetCommand{
			CharacterID: characterID, Run: body.SetRun.GetRun(), Seq: seq,
		})
	case *gamev1.ClientMessage_SetSeclusion:
		return world.sendToZoneLayer(tags, command.ZoneLayerCharacterSeclusionSetCommand{
			CharacterID: characterID, On: body.SetSeclusion.GetOn(),
		})
	case *gamev1.ClientMessage_Breakthrough:
		pills := make([]state.InventoryItemID, 0, len(body.Breakthrough.GetInventoryItemIds()))
		for _, id := range body.Breakthrough.GetInventoryItemIds() {
			pills = append(pills, state.InventoryItemID(id))
		}
		return world.sendToZoneLayer(tags, command.ZoneLayerCharacterBreakthroughCommand{
			CharacterID: characterID, Pills: pills,
		})
	case *gamev1.ClientMessage_Say:
		return world.sendToZoneLayer(tags, command.ZoneLayerCharacterSayCommand{
			CharacterID: characterID, Kind: state.BubbleKind(body.Say.GetKind()),
			Variant: body.Say.GetVariant(),
		})
	case *gamev1.ClientMessage_SpendPotential:
		return world.sendToZoneLayer(tags, command.ZoneLayerCharacterPotentialSpendCommand{
			CharacterID: characterID, GroupName: body.SpendPotential.GetGroup(),
			Points: body.SpendPotential.GetPoints(),
		})
	case *gamev1.ClientMessage_ResetPotential:
		return world.sendToZoneLayer(tags, command.ZoneLayerCharacterPotentialResetCommand{
			CharacterID: characterID,
		})
	case *gamev1.ClientMessage_SetAuto:
		set := body.SetAuto
		if set.GetTargetKinds() > autoTargetKindsMask ||
			set.GetPickupGroups() > autoPickupGroupsMask {
			return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE)
		}
		return world.sendToZoneLayer(tags, command.ZoneLayerCharacterAutoModeSetCommand{
			CharacterID: characterID, On: set.GetOn(),
			TargetKinds:         state.AutoTargetKinds(set.GetTargetKinds()),
			PickupGroups:        state.AutoPickupGroups(set.GetPickupGroups()),
			SkipOwnedSkillBooks: set.GetSkipOwnedSkillBooks(), ItemsFirst: set.GetItemsFirst(),
		})
	}
	if itemCommand, isItem := itemCommandOf(characterID, &clientMessage); isItem {
		return world.sendToZoneLayer(tags, itemCommand)
	}
	return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE)
}

// createCharacter asks the world to make the character of a player that has none. The directory
// knows a new character before its player is told of it, so a player that was told has one here;
// the world makes no second one either, when two arrive before it answers.
func (world *World) createCharacter(
	playerID state.PlayerID, create *gamev1.CreateCharacter,
) gateway.RefusalCode {
	if _, has := world.directory.CharacterOfPlayer(playerID); has {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_HAS_CHARACTER)
	}
	name := strings.TrimSpace(create.GetName())
	if !world.isAllowedName(name) {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_NAME)
	}
	lookID := create.GetLookId()
	if lookID == 0 || int(lookID) > world.config.LookCount {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_LOOK)
	}
	startZone := int(create.GetStartZone())
	if !slices.Contains(world.config.StartZones, startZone) {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_START_ZONE)
	}
	return sent(world.commands.SendToWorld(command.WorldPlayerCharacterCreateCommand{
		PlayerID: playerID, Name: name, GroupID: state.GroupID(create.GetGroupId()),
		LookID: state.LookID(lookID), StartZone: startZone,
	}))
}

// joinWorld asks the world to bring the character of the player in. A player whose character the
// world does not know (its states were lost) has the link of its account deleted, and is told to
// make a new one.
func (world *World) joinWorld(playerID state.PlayerID) gateway.RefusalCode {
	characterID, has := world.directory.CharacterOfPlayer(playerID)
	if !has {
		if err := world.accounts.UnlinkCharacter(auth.PlayerID(playerID)); err != nil {
			logging.Error("gatewaygame: the link of a lost character was not deleted",
				"player", playerID, "err", err)
		}
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_NO_CHARACTER)
	}
	return sent(world.commands.SendToWorld(command.WorldPlayerJoinCommand{
		PlayerID: playerID, CharacterID: characterID,
	}))
}

func (world *World) moveTo(
	characterID state.CharacterID, tags state.Tags, seq uint32, move *gamev1.MoveTo,
) gateway.RefusalCode {
	points := move.GetPoints()
	if len(points) == 0 || len(points) > world.config.MaxMovePoints {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MOVE)
	}
	vecs := make([]state.Vec, 0, len(points))
	for _, point := range points {
		vecs = append(vecs, state.Vec{X: point.GetX(), Y: point.GetY()})
	}
	return world.sendToZoneLayer(
		tags, command.ZoneLayerCharacterMoveToCommand{
			CharacterID: characterID, Points: vecs, Seq: seq,
		},
	)
}

func (world *World) chat(
	characterID state.CharacterID, tags state.Tags, chat *gamev1.Chat,
) gateway.RefusalCode {
	text := chat.GetText()
	if text == "" || len(text) > world.config.MaxTextBytes || !utf8.ValidString(text) {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_TEXT)
	}
	switch chat.GetScope() {
	case gamev1.ChatScope_CHAT_SCOPE_ZONELAYER:
		return world.sendToZoneLayer(
			tags, command.ZoneLayerChatSendCommand{FromID: characterID, Text: text},
		)
	case gamev1.ChatScope_CHAT_SCOPE_ZONE:
		zoneID, ok := tags.IDOfKind(state.ZoneTagKind)
		if !ok {
			return refusal(gamev1.RefusalReason_REFUSAL_REASON_NOT_IN_WORLD)
		}
		return sent(world.commands.SendToZone(
			sim.StateID(zoneID), command.ZoneChatSendCommand{FromID: characterID, Text: text},
		))
	}
	return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE)
}

// sendToZoneLayer gives the command to the zonelayer that the tags say the character is in.
func (world *World) sendToZoneLayer(
	tags state.Tags, command sim.Command[*zonelayerstate.State],
) gateway.RefusalCode {
	zoneLayerID, ok := tags.IDOfKind(state.ZoneLayerTagKind)
	if !ok {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_NOT_IN_WORLD)
	}
	return sent(world.commands.SendToZoneLayer(sim.StateID(zoneLayerID), command))
}

// whereIs is the character that the player plays and the tags of where it is, and false when the
// player has no character that stands in a zonelayer.
func (world *World) whereIs(playerID state.PlayerID) (state.CharacterID, state.Tags, bool) {
	characterID, ok := world.directory.CharacterOfPlayer(playerID)
	if !ok {
		return 0, state.Tags{}, false
	}
	tags := world.directory.TagsOfCharacter(characterID)
	if _, standing := tags.IDOfKind(state.ZoneLayerTagKind); !standing {
		return 0, state.Tags{}, false
	}
	return characterID, tags, true
}

func (world *World) isAllowedName(name string) bool {
	length := utf8.RuneCountInString(name)
	if length == 0 || length > world.config.MaxNameLength || !utf8.ValidString(name) {
		return false
	}
	return !strings.ContainsFunc(name, unicode.IsControl)
}

// playerOf is the player of the claim of a connection.
func playerOf(claims []delivery.ClaimKey) (state.PlayerID, bool) {
	for _, claim := range claims {
		if claim.Kind == state.PlayerClaimKind {
			return state.PlayerID(claim.ID), true
		}
	}
	return 0, false
}

func refusal(reason gamev1.RefusalReason) gateway.RefusalCode {
	return gateway.RefusalCode(reason)
}

// sent says whether the engine took the command.
func sent(taken bool) gateway.RefusalCode {
	if taken {
		return gateway.RefusalAccepted
	}
	return refusal(gamev1.RefusalReason_REFUSAL_REASON_BUSY)
}
