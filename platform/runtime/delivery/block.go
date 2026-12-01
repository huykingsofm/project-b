package delivery

// Block is the events of one channel at one tick, in the order they happened, as the entries of a
// frame. It holds the numbers of the events and not their bytes: the entries of the tick are
// encoded once and shared by every block that holds them, and the one that writes a frame puts
// them one after the other (AppendTo). It is made once and shared by every connection that
// subscribes to the channel, and nothing changes it after.
type Block struct {
	Channel Channel
	Tick    uint64

	// entries is the entry of each event of the tick, by its number: all that were encoded
	entries [][]byte
	// numbers is the events of the block, and size the bytes of their entries
	numbers []uint32
	size    int

	// the connections of the channel when the block was made, for the Hub to give it to
	subscribers *channelSubscribers
}

// NewBlock makes a block of the entries given, in that order, for the tests and the benchmarks of
// whoever writes a frame.
func NewBlock(channel Channel, tick uint64, entries ...[]byte) *Block {
	b := &Block{Channel: channel, Tick: tick, entries: entries}
	for number := range entries {
		b.add(uint32(number))
	}
	return b
}

// Count is how many events the block holds.
func (b *Block) Count() int { return len(b.numbers) }

// Size is how many bytes their entries are, put one after the other.
func (b *Block) Size() int { return b.size }

// AppendTo puts the entries of the events of the block one after the other at the end of dst.
func (b *Block) AppendTo(dst []byte) []byte {
	for _, number := range b.numbers {
		dst = append(dst, b.entries[number]...)
	}
	return dst
}

// add puts the event with the number in the block.
func (b *Block) add(number uint32) {
	b.numbers = append(b.numbers, number)
	b.size += len(b.entries[number])
}
