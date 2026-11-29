// Package gatewaygame is what the gateway needs of this game: the claim of a player, and a message
// of a client turned into the command of the simulation for the character of that player. The
// character is never in the message: it is the one that the directory says the player plays, so a
// client cannot act as another.
package gatewaygame

import (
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
)

var _ gateway.World = (*World)(nil)

// directionOf is the direction of the simulation for each direction of the protocol; the one that
// is not here is no direction, and a move needs one.
var directionOf = map[gamev1.Dir]state.Dir{
	gamev1.Dir_DIR_NORTH:      state.North,
	gamev1.Dir_DIR_NORTH_EAST: state.NorthEast,
	gamev1.Dir_DIR_EAST:       state.East,
	gamev1.Dir_DIR_SOUTH_EAST: state.SouthEast,
	gamev1.Dir_DIR_SOUTH:      state.South,
	gamev1.Dir_DIR_SOUTH_WEST: state.SouthWest,
	gamev1.Dir_DIR_WEST:       state.West,
	gamev1.Dir_DIR_NORTH_WEST: state.NorthWest,
}

// Config is the limits of what a client may ask. A value that is zero takes the one in the
// comment.
type Config struct {
	// MaxMoveTicks is how many ticks a move may hold its direction (20, a second at 20 ticks a
	// second)
	MaxMoveTicks uint32
	// MaxNameLength is how many characters the name of a character has at most (24)
	MaxNameLength int
	// MaxTextBytes is how many bytes the text of a chat has at most (200)
	MaxTextBytes int
}

// Directory says who plays whom and where each character is; the directory of the delivery does.
type Directory interface {
	CharacterOfPlayer(id state.PlayerID) (state.CharacterID, bool)
	TagsOfCharacter(id state.CharacterID) state.Tags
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
	config    Config
}

// New makes the world of the gateway: what a connection of a player holds, and the commands that
// its messages become.
func New(directory Directory, commands CommandSender, config Config) *World {
	if config.MaxMoveTicks == 0 {
		config.MaxMoveTicks = 20
	}
	if config.MaxNameLength == 0 {
		config.MaxNameLength = 24
	}
	if config.MaxTextBytes == 0 {
		config.MaxTextBytes = 200
	}
	return &World{directory: directory, commands: commands, config: config}
}

// ClaimsOf is the claim on the player: what it plays is found from the events of the game, not from
// a second claim.
func (w *World) ClaimsOf(player auth.PlayerID) []delivery.ClaimKey {
	return []delivery.ClaimKey{{Kind: state.PlayerClaimKind, ID: uint64(player)}}
}

// Command turns the bytes of a ClientMessage into the command of the simulation for the character
// of the player that the claims hold, and gives it to the engine that takes it. It returns why it
// did not, as a game.v1.RefusalReason, or RefusalAccepted.
func (w *World) Command(claims []delivery.ClaimKey, message []byte) gateway.RefusalCode {
	playerID, ok := playerOf(claims)
	if !ok {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE)
	}
	var clientMessage gamev1.ClientMessage
	if err := proto.Unmarshal(message, &clientMessage); err != nil {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE)
	}
	if enter := clientMessage.GetEnterWorld(); enter != nil {
		return w.enterWorld(playerID, enter)
	}
	characterID, tags, ok := w.whereIs(playerID)
	if !ok {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_NOT_IN_WORLD)
	}
	switch body := clientMessage.GetBody().(type) {
	case *gamev1.ClientMessage_Move:
		return w.move(characterID, tags, body.Move)
	case *gamev1.ClientMessage_Attack:
		target := state.CharacterID(body.Attack.GetTargetCharacterId())
		return w.sendToZoneLayer(tags, command.ZoneLayerCharacterNormalAttackTriggerCommand{
			CharacterID: characterID, TargetID: target,
		})
	case *gamev1.ClientMessage_PickUp:
		return w.sendToZoneLayer(tags, command.ZoneLayerCharacterItemPickupCommand{
			CharacterID: characterID, ItemEntityID: state.EntityID(body.PickUp.GetItemEntityId()),
		})
	case *gamev1.ClientMessage_TakeExit:
		return w.sendToZoneLayer(tags, command.ZoneLayerCharacterExitToCommand{
			CharacterID: characterID, ExitEntityID: state.EntityID(body.TakeExit.GetExitEntityId()),
		})
	case *gamev1.ClientMessage_Chat:
		return w.chat(characterID, tags, body.Chat)
	}
	return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE)
}

// enterWorld asks the world to give the player a character, which it does only once.
func (w *World) enterWorld(playerID state.PlayerID, enter *gamev1.EnterWorld) gateway.RefusalCode {
	name := strings.TrimSpace(enter.GetName())
	if !w.isAllowedName(name) {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_NAME)
	}
	if !w.commands.SendToWorld(command.WorldPlayerJoinCommand{PlayerID: playerID, Name: name}) {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BUSY)
	}
	return gateway.RefusalAccepted
}

func (w *World) move(
	characterID state.CharacterID, tags state.Tags, move *gamev1.Move,
) gateway.RefusalCode {
	dir, ok := directionOf[move.GetDir()]
	if !ok || move.GetTicks() == 0 || move.GetTicks() > w.config.MaxMoveTicks {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MOVE)
	}
	return w.sendToZoneLayer(tags, command.ZoneLayerCharacterMoveCommand{
		CharacterID: characterID, Dir: dir, Ticks: move.GetTicks(),
	})
}

func (w *World) chat(
	characterID state.CharacterID, tags state.Tags, chat *gamev1.Chat,
) gateway.RefusalCode {
	text := chat.GetText()
	if text == "" || len(text) > w.config.MaxTextBytes || !utf8.ValidString(text) {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_TEXT)
	}
	switch chat.GetScope() {
	case gamev1.ChatScope_CHAT_SCOPE_ZONELAYER:
		return w.sendToZoneLayer(
			tags, command.ZoneLayerChatSendCommand{FromID: characterID, Text: text},
		)
	case gamev1.ChatScope_CHAT_SCOPE_ZONE:
		zoneID, ok := tags.IDOfKind(state.ZoneTagKind)
		if !ok {
			return refusal(gamev1.RefusalReason_REFUSAL_REASON_NOT_IN_WORLD)
		}
		return sent(w.commands.SendToZone(
			sim.StateID(zoneID), command.ZoneChatSendCommand{FromID: characterID, Text: text},
		))
	}
	return refusal(gamev1.RefusalReason_REFUSAL_REASON_BAD_MESSAGE)
}

// sendToZoneLayer gives the command to the zonelayer that the tags say the character is in.
func (w *World) sendToZoneLayer(
	tags state.Tags, c sim.Command[*zonelayerstate.State],
) gateway.RefusalCode {
	zoneLayerID, ok := tags.IDOfKind(state.ZoneLayerTagKind)
	if !ok {
		return refusal(gamev1.RefusalReason_REFUSAL_REASON_NOT_IN_WORLD)
	}
	return sent(w.commands.SendToZoneLayer(sim.StateID(zoneLayerID), c))
}

// whereIs is the character that the player plays and the tags of where it is, and false when the
// player has no character that stands in a zonelayer.
func (w *World) whereIs(playerID state.PlayerID) (state.CharacterID, state.Tags, bool) {
	characterID, ok := w.directory.CharacterOfPlayer(playerID)
	if !ok {
		return 0, state.Tags{}, false
	}
	tags := w.directory.TagsOfCharacter(characterID)
	if _, standing := tags.IDOfKind(state.ZoneLayerTagKind); !standing {
		return 0, state.Tags{}, false
	}
	return characterID, tags, true
}

func (w *World) isAllowedName(name string) bool {
	length := utf8.RuneCountInString(name)
	if length == 0 || length > w.config.MaxNameLength || !utf8.ValidString(name) {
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
