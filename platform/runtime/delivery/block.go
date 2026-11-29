package delivery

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
}
