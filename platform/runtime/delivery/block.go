package delivery

import "slices"

// Block is the events of one channel at one tick, in the order they happened, as the entries of a
// frame put one after the other. It is made once and shared by every connection that subscribes
// to the channel, and nothing changes it after.
type Block struct {
	Channel Channel
	Tick    uint64
	// Count is how many events the block holds, and Bytes their entries
	Count int
	Bytes []byte

	// the number of the last event that was added, which is how an event that goes to a channel
	// twice is added once
	lastNumber uint32
	// the number of each event of the block, and where its entry ends in Bytes, to leave out of a
	// frame the events that another block of the connection holds
	numbers []uint32
	ends    []int
}

// add puts the entry of an event in the block, unless it is the one that was added last, or it has
// no bytes (an event that a client is never told).
func (b *Block) add(number uint32, entry []byte) {
	if len(entry) == 0 {
		return
	}
	if b.Count > 0 && b.lastNumber == number {
		return
	}
	b.Bytes = append(b.Bytes, entry...)
	b.Count++
	b.lastNumber = number
	b.numbers = append(b.numbers, number)
	b.ends = append(b.ends, len(b.Bytes))
}

// withoutSeen is the block with the events that are in `seen` left out, and the block itself when
// it holds none of them: a block that is shared stays as it is, and a connection that is given an
// event by two of its channels is given a copy of the second block that has the others only. It
// puts the events of the block in `seen`.
func (b *Block) withoutSeen(seen *eventSet) *Block {
	repeated := slices.ContainsFunc(b.numbers, seen.has)
	if !repeated {
		for _, number := range b.numbers {
			seen.add(number)
		}
		return b
	}
	// the copy is made once and holds no numbers: it is only read by the frame of one connection
	kept := &Block{Channel: b.Channel, Tick: b.Tick, Bytes: make([]byte, 0, len(b.Bytes))}
	start := 0
	for i, number := range b.numbers {
		if !seen.has(number) {
			seen.add(number)
			kept.Bytes = append(kept.Bytes, b.Bytes[start:b.ends[i]]...)
			kept.Count++
		}
		start = b.ends[i]
	}
	return kept
}

// eventSet is a set of the numbers of the events of a tick, that is emptied at once by starting a
// new epoch.
type eventSet struct {
	at    []uint32
	epoch uint32
}

// reset empties the set, for numbers below n.
func (s *eventSet) reset(n int) {
	s.epoch++
	if s.epoch == 0 {
		clear(s.at)
		s.epoch = 1
	}
	if len(s.at) < n {
		s.at = append(s.at, make([]uint32, n-len(s.at))...)
	}
}

func (s *eventSet) has(number uint32) bool { return s.at[number] == s.epoch }

func (s *eventSet) add(number uint32) { s.at[number] = s.epoch }
