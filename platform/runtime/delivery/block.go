package delivery

import "sync"

// EncodedEvent is an event as bytes, with its number in the tick of its engine: the same for every
// connection, so a client puts the events of different channels in order and drops one that came
// twice.
type EncodedEvent struct {
	Number uint32
	Bytes  []byte
}

// Block is the events of one channel at one tick, in the order they happened. It is made once and
// shared by every connection that listens to the channel, and nothing changes it after.
type Block struct {
	Channel Channel
	Tick    uint64
	Events  []EncodedEvent

	once sync.Once
	wire []byte
}

// Wire returns the block as the bytes of the wire, made by the function the first time and kept
// for every connection after. The function must always be the same one.
func (b *Block) Wire(encode func(events []EncodedEvent) []byte) []byte {
	b.once.Do(func() { b.wire = encode(b.Events) })
	return b.wire
}
