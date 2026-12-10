package replay

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/journal/eventlog"
	"github.com/huykingsofm/project-b/platform/sim"
)

// copyKey names a copy of an engine: whose, and the tick it was taken at.
type copyKey struct {
	source sim.StateID
	tick   uint64
}

// index is what a replay has to know of the whole of the logs before it runs the first tick, kept
// small: a number for each message and a count for each copy that is read. It is made by one pass
// over each log, from the tick an engine starts at.
type index struct {
	// maxQueueSize is how many commands the busiest tick of any engine takes in, and so how large
	// the queue of commands has to be for the replay to put them all in before the tick runs.
	maxQueueSize int
	// copyReads is how many reads there are of each copy: the copy is kept until all have been
	// made.
	copyReads map[copyKey]int
	// msgsToBeReturned says which messages came back undelivered.
	msgsToBeReturned map[messageKey]bool
	// inboundMessageHash is the hash of each message as the log of its receiver took it (Inbound):
	// the sender, replayed, has to send the same.
	inboundMessageHash map[messageKey]uint64
	// retiredAt is the tick at which each engine whose log ends with Retired was retired.
	retiredAt map[sim.StateID]uint64
	// inits is the record that begins the log of each engine that starts at the tick 0: the
	// engine as it was made.
	inits map[sim.StateID]eventlog.Init
}

// buildIndex reads each log once. It returns an error when a log cannot be read and when a log
// was made with another seed than the one of the builder.
func buildIndex(
	logs Logs, seed uint64, queueSize int, starts map[sim.StateID]uint64,
) (*index, error) {
	logIndex := &index{
		maxQueueSize: queueSize, copyReads: map[copyKey]int{},
		msgsToBeReturned: map[messageKey]bool{}, inboundMessageHash: map[messageKey]uint64{},
		retiredAt: map[sim.StateID]uint64{}, inits: map[sim.StateID]eventlog.Init{},
	}
	for _, address := range logs.Engines() {
		if err := logIndex.add(logs, address, seed, starts[address]); err != nil {
			return nil, fmt.Errorf("the log of %v: %w", address, err)
		}
	}
	// an engine that was retired published nothing at the tick it was retired at, and what it
	// published is gone with it: a read finds the copy of a tick it ran, or nothing
	for copy := range logIndex.copyReads {
		if tick, retired := logIndex.retiredAt[copy.source]; retired && copy.tick >= tick {
			return nil, fmt.Errorf(
				"a read names the copy of the tick %d of %v, which was removed at the tick %d",
				copy.tick, copy.source, tick,
			)
		}
	}
	return logIndex, nil
}

// add reads the log of an engine that starts at the tick start. What the records of the ticks up
// to start say is in the checkpoint it starts from, so they are not looked at.
func (index *index) add(logs Logs, address sim.StateID, seed, start uint64) error {
	src, err := logs.Open(address, start)
	if err != nil {
		return err
	}
	defer src.Close()
	var tick uint64
	// what the engine takes in at the tick: commands, messages, messages that came back
	takenCommands := 0
	recordsOfTheTick := 0
	first := true
	for src.Next() {
		rec := src.Record()
		if first {
			first = false
			if s, ok := src.(eventlog.Seeded); ok && s.Seed() != seed {
				return fmt.Errorf(
					"it was made with the seed %d and the builder has %d", s.Seed(), seed,
				)
			}
		}
		if rec.Tick <= start {
			continue
		}
		if rec.Tick != tick {
			tick, takenCommands, recordsOfTheTick = rec.Tick, 0, 0
		}
		if _, retired := index.retiredAt[address]; retired {
			return fmt.Errorf("a record of the tick %d is after the engine was retired", rec.Tick)
		}
		recordsOfTheTick++
		switch body := rec.Body.(type) {
		case eventlog.Retired:
			// the engine ran no tick: the frame of its retirement holds this record and no other
			if recordsOfTheTick > 1 {
				return fmt.Errorf("the tick %d, at which the engine was retired, has other records",
					rec.Tick)
			}
			index.retiredAt[address] = rec.Tick
		case eventlog.Inbound:
			index.inboundMessageHash[keyOf(body.Message.Head())] =
				eventlog.HashMessage(body.Message)
		case eventlog.Command:
			takenCommands++
		case eventlog.Init:
			index.inits[address] = body
		case eventlog.Returned:
			index.msgsToBeReturned[keyOf(body.Header)] = true
		case eventlog.StableRead:
			if body.CopyTick > 0 {
				index.copyReads[copyKey{body.Source, body.CopyTick}]++
			}
		}
		// all of them are in the queue before the tick runs
		index.maxQueueSize = max(index.maxQueueSize, takenCommands+1)
	}
	return src.Err()
}
