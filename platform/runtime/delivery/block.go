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

	// the connections of the channel when the block was made, for the Hub to give it to
	subscribers *channelSubscribers
}

// add puts the entry of an event in the block, unless it has no bytes (an event that a client is
// never told).
func (b *Block) add(entry []byte) {
	if len(entry) == 0 {
		return
	}
	b.Bytes = append(b.Bytes, entry...)
	b.Count++
}
