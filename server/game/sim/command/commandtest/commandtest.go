// Package commandtest has commands that the tests of the codecs need and no game has: ones that
// cannot be written or read.
package commandtest

import (
	"errors"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/command"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// StrangerCommand has an ID that is not in the register, so it has no decoder and cannot be read
// back.
type StrangerCommand struct{}

func (StrangerCommand) ID() sim.CommandID           { return 60000 }
func (StrangerCommand) Encode(*binary.Writer) error { return nil }

// FailingCommand is in the register but cannot be written.
type FailingCommand struct{}

func (FailingCommand) ID() sim.CommandID { return command.ZoneChatSendCommandID }

func (FailingCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(1) // some bytes before it fails
	return errors.New("cannot write")
}
