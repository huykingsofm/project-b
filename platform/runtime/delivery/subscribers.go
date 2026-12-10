package delivery

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
)

// subscribers is who subscribes to what, for the goroutine of the Hub: the connections of each
// channel and the connections of each engine, in the order they started to subscribe.
type subscribers struct {
	ofChannel map[Channel]*channelSubscribers
	ofEngine  map[sim.StateID][]*Connection
}

// channelSubscribers is the connections of a channel, and the block that the events of the tick
// that is being fanned out have made for it, which the Hub clears when it has given it out.
type channelSubscribers struct {
	connections []*Connection
	block       *Block
}

func newSubscribers() *subscribers {
	return &subscribers{
		ofChannel: map[Channel]*channelSubscribers{}, ofEngine: map[sim.StateID][]*Connection{},
	}
}

func (subscribers *subscribers) addChannel(channel Channel, connection *Connection) {
	subs := subscribers.ofChannel[channel]
	if subs == nil {
		subs = &channelSubscribers{}
		subscribers.ofChannel[channel] = subs
	}
	subs.connections = append(subs.connections, connection)
}

func (subscribers *subscribers) removeChannel(channel Channel, connection *Connection) {
	subs := subscribers.ofChannel[channel]
	if subs == nil {
		return
	}
	subs.connections = slices.DeleteFunc(subs.connections, matchesConnection(connection))
	if len(subs.connections) == 0 {
		delete(subscribers.ofChannel, channel)
	}
}

func (subscribers *subscribers) addEngine(engine sim.StateID, connection *Connection) {
	subscribers.ofEngine[engine] = append(subscribers.ofEngine[engine], connection)
}

func (subscribers *subscribers) removeEngine(engine sim.StateID, connection *Connection) {
	rest := slices.DeleteFunc(subscribers.ofEngine[engine], matchesConnection(connection))
	if len(rest) == 0 {
		delete(subscribers.ofEngine, engine)
		return
	}
	subscribers.ofEngine[engine] = rest
}

func matchesConnection(wanted *Connection) func(*Connection) bool {
	return func(c *Connection) bool { return c == wanted }
}
