package delivery

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/channels"
	"github.com/huykingsofm/project-b/shared/logging"
)

// Config is what a Hub is made of: the ports of the game, the published copies of the engines, and
// the limits. A limit that is zero takes the value in the comment.
type Config[V any] struct {
	Tags      TagTracker
	Interests InterestMaker
	Routes    EventRouter
	Events    EventEncoder
	Views     ViewBuilder[V]
	// Copies is where the published copies of the engines are read: the StateStore of the cluster
	Copies stable.CopySource

	// QueueSize is how many deliveries wait for a connection that does not read, before it is
	// closed (256)
	QueueSize int
	// BacklogWarnAt is the length of the list of the dispatcher above which it is logged (100000),
	// and WarnEvery how often at most (10 seconds)
	BacklogWarnAt int
	WarnEvery     time.Duration
	// StateEvery is the period of the rounds that answer the requests for a state (10
	// milliseconds), StateBuildsPerRound how many states a round makes at most (64), and StateWait
	// how long a request waits for the copy it needs (5 seconds)
	StateEvery          time.Duration
	StateBuildsPerRound int
	StateWait           time.Duration
	// StateMaxTicksAhead is how far above the latest tick of an engine a request may ask for a
	// state (10 ticks), and CopyLagWarnTicks how far the published copy of an engine may be behind
	// its latest tick before it is logged (10 ticks)
	StateMaxTicksAhead uint64
	CopyLagWarnTicks   uint64
}

// Hub carries the events of the engines to the connections. It is the emitter that every engine
// gives its events to, and it is safe for any goroutine to use; the events, the claims and the
// requests are all handled in order by the goroutine that Run starts.
type Hub[V any] struct {
	config Config[V]
	claims *ClaimTable
	inbox  *channels.Unbounded[func()]
	states *stateServer[V]
	nextID atomic.Uint64

	// owned by the goroutine of Run
	connections map[ConnectionID]*Connection
	listeners   *listeners
	lastTick    map[sim.StateID]uint64
	overflowed  []*Connection
}

// NewHub makes a hub. It returns an error when a port of the game is missing.
func NewHub[V any](config Config[V]) (*Hub[V], error) {
	if config.Tags == nil || config.Interests == nil || config.Routes == nil ||
		config.Events == nil || config.Views == nil || config.Copies == nil {
		return nil, errors.New("delivery: a hub needs every port of the game and the copies")
	}
	config.QueueSize = orDefault(config.QueueSize, 256)
	config.BacklogWarnAt = orDefault(config.BacklogWarnAt, 100000)
	config.WarnEvery = orDefault(config.WarnEvery, 10*time.Second)
	config.StateEvery = orDefault(config.StateEvery, 10*time.Millisecond)
	config.StateBuildsPerRound = orDefault(config.StateBuildsPerRound, 64)
	config.StateWait = orDefault(config.StateWait, 5*time.Second)
	config.StateMaxTicksAhead = orDefault(config.StateMaxTicksAhead, 10)
	config.CopyLagWarnTicks = orDefault(config.CopyLagWarnTicks, 10)
	h := &Hub[V]{
		config:      config,
		claims:      NewClaimTable(),
		inbox:       channels.NewUnbounded[func()](),
		connections: map[ConnectionID]*Connection{},
		listeners:   newListeners(),
		lastTick:    map[sim.StateID]uint64{},
	}
	h.inbox.WarnAbove(config.BacklogWarnAt, config.WarnEvery, func(backlog int) {
		logging.Warn("the queue of the dispatcher is long", "backlog", backlog)
	})
	h.states = newStateServer(h)
	return h, nil
}

// Run handles the events, the claims and the requests until the context ends, and answers the
// requests for a state on a goroutine of its own. When the context ends it handles what was sent
// before, and then closes every connection with ErrHubStopped and frees its claims.
func (h *Hub[V]) Run(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Go(func() { h.states.run(ctx) })
	for {
		batch, ok := h.inbox.Take(ctx)
		if !ok {
			break
		}
		h.handle(batch)
	}
	h.inbox.Close()
	h.handle(h.inbox.TakeNow())
	for _, id := range sortedConnectionIDs(h.connections) {
		h.closeConnection(h.connections[id], ErrHubStopped)
	}
	wg.Wait()
}

// Emit is what an engine gives its events to, at every tick, with no events as well. It never
// waits.
func (h *Hub[V]) Emit(from sim.StateID, tick uint64, events []sim.Event) {
	h.inbox.Send(func() { h.fanOut(from, tick, events) })
}

// EngineRetired tells the hub that an engine ended and will emit no more (an engine tells the
// emitter that has this method when it retires): the connections that listened to it are told
// Unsubscribed, and the game forgets what it kept about it.
func (h *Hub[V]) EngineRetired(engine sim.StateID) {
	h.inbox.Send(func() { h.dropEngine(engine) })
}

// Open makes a connection, which listens to what the game says an empty one listens to. A
// connection made after the hub stopped is closed with ErrHubStopped.
func (h *Hub[V]) Open() *Connection {
	c := newConnection(ConnectionID(h.nextID.Add(1)), h.config.QueueSize)
	if !h.inbox.Send(func() {
		h.connections[c.id] = c
		h.refresh(c)
	}) {
		c.close(ErrHubStopped)
	}
	return c
}

// Close ends the connection: it is closed at once, its claims are free at once, and the Hub stops
// listening for it.
func (h *Hub[V]) Close(c *Connection) {
	c.close(ErrConnectionClosed)
	h.claims.Release(c.id)
	h.inbox.Send(func() { h.closeConnection(c, ErrConnectionClosed) })
}

// Attach gives the claims to the connection, and from the next event of the stream on it listens
// to what the game says those claims listen to. It returns an error that wraps ErrClaimHeld or
// ErrClaimKindHeld and changes nothing when it cannot, and ErrHubStopped when the hub has stopped.
func (h *Hub[V]) Attach(c *Connection, claims []ClaimKey) error {
	if err := h.claims.Attach(c.id, claims); err != nil {
		return err
	}
	if !h.inbox.Send(func() { h.refresh(c) }) {
		h.claims.Release(c.id)
		return ErrHubStopped
	}
	return nil
}

// Holder returns the connection that holds the claim.
func (h *Hub[V]) Holder(claim ClaimKey) (ConnectionID, bool) { return h.claims.Holder(claim) }

// RequestState asks for the state of an engine for the connection, at the tick given or later, of
// the generation the connection was told. What comes back is a StateReady or a StateRefused in the
// queue of the connection. A repeated request for the same generation is ignored.
func (h *Hub[V]) RequestState(c *Connection, engine sim.StateID, generation, minTick uint64) {
	h.inbox.Send(func() { h.takeStateRequest(c, engine, generation, minTick) })
}

// Flush returns when everything that was sent to the hub before the call has been handled; Run
// must be running. A test or a stop uses it to know that the hub has caught up.
func (h *Hub[V]) Flush() {
	handled := make(chan struct{})
	if h.inbox.Send(func() { close(handled) }) {
		<-handled
	}
}

// Backlog is how many events, claims and requests wait to be handled.
func (h *Hub[V]) Backlog() int { return h.inbox.Backlog() }

// handle runs the steps in order, and closes the connections that did not read after each.
func (h *Hub[V]) handle(steps []func()) {
	for _, step := range steps {
		step()
		h.closeOverflowed()
	}
}

func (h *Hub[V]) fanOut(from sim.StateID, tick uint64, events []sim.Event) {
	h.lastTick[from] = tick
	toSend := map[*Connection][]*Block{}
	for _, block := range h.buildBlocks(from, tick, events) {
		for _, c := range h.listeners.ofChannel[block.Channel] {
			toSend[c] = append(toSend[c], block)
		}
	}
	for _, c := range h.listeners.ofEngine[from] {
		h.push(c, TickFrame{
			Engine: from, Tick: tick, Generation: c.links[from].generation, Blocks: toSend[c],
		})
	}
	h.followTags(from, events)
}

// buildBlocks makes one block for each channel that has an event and a connection that listens to
// it. An event is encoded once, however many channels it has, and not at all when no connection
// listens to any.
func (h *Hub[V]) buildBlocks(from sim.StateID, tick uint64, events []sim.Event) []*Block {
	var blocks []*Block
	index := map[Channel]*Block{}
	for i, event := range events {
		var encoded []byte
		isEncoded := false
		for _, key := range h.config.Routes.Resolve(from, event) {
			channel := Channel{Engine: from, Key: key}
			if len(h.listeners.ofChannel[channel]) == 0 {
				continue
			}
			if !isEncoded {
				encoded, isEncoded = h.config.Events.EncodeEvent(from, event), true
			}
			block := index[channel]
			if block == nil {
				block = &Block{Channel: channel, Tick: tick}
				index[channel] = block
				blocks = append(blocks, block)
			}
			if n := len(block.Events); n > 0 && block.Events[n-1].Number == uint32(i) {
				continue // the same channel twice for one event
			}
			block.Events = append(block.Events, EncodedEvent{Number: uint32(i), Bytes: encoded})
		}
	}
	return blocks
}

// followTags lets the game take the events into its tags, and makes the connections that hold what
// changed listen to what they should from the next event of the stream.
func (h *Hub[V]) followTags(from sim.StateID, events []sim.Event) {
	var changed []ClaimKey
	for _, event := range events {
		for _, claim := range h.config.Tags.ApplyEvent(from, event) {
			if !slices.Contains(changed, claim) {
				changed = append(changed, claim)
			}
		}
	}
	h.refreshClaimHolders(changed)
}

// dropEngine ends the listening of every connection to an engine that retired, and lets the game
// forget it.
func (h *Hub[V]) dropEngine(engine sim.StateID) {
	for _, c := range slices.Clone(h.listeners.ofEngine[engine]) {
		h.stopEngine(c, engine)
	}
	delete(h.lastTick, engine)
	h.refreshClaimHolders(h.config.Tags.EngineRetired(engine))
}

// refreshClaimHolders makes the connections that hold the claims listen to what they should.
func (h *Hub[V]) refreshClaimHolders(claims []ClaimKey) {
	for _, claim := range claims {
		if id, ok := h.claims.Holder(claim); ok {
			if c := h.connections[id]; c != nil {
				h.refresh(c)
			}
		}
	}
}

// refresh makes the connection listen to what the game says its claims listen to: it starts the
// channels it did not listen to and stops the ones it should not, for each engine in turn.
func (h *Hub[V]) refresh(c *Connection) {
	if c.isClosed() {
		return
	}
	wanted := map[sim.StateID]map[ChannelKey]struct{}{}
	for _, channel := range h.config.Interests.Interest(h.claims.ClaimsOf(c.id)) {
		if wanted[channel.Engine] == nil {
			wanted[channel.Engine] = map[ChannelKey]struct{}{}
		}
		wanted[channel.Engine][channel.Key] = struct{}{}
	}
	for _, engine := range sortedEngines(c.links) {
		if _, ok := wanted[engine]; !ok {
			h.stopEngine(c, engine)
		}
	}
	for _, engine := range sortedEngines(wanted) {
		h.syncEngine(c, engine, wanted[engine])
	}
}

// syncEngine changes what the connection listens to in the engine to the wanted channels. When the
// connection starts with the engine, or a channel starts or stops, it is a new generation and the
// connection is told: the events of a channel change the state of the engine, so what a client has
// of it is not enough for the channels it listens to now.
func (h *Hub[V]) syncEngine(c *Connection, engine sim.StateID, wanted map[ChannelKey]struct{}) {
	link := c.links[engine]
	changed := false
	if link == nil {
		link = &engineLink{channels: map[ChannelKey]struct{}{}}
		c.links[engine] = link
		h.listeners.addEngine(engine, c)
		changed = true
	}
	for key := range link.channels {
		if _, ok := wanted[key]; !ok {
			h.listeners.removeChannel(Channel{Engine: engine, Key: key}, c)
			delete(link.channels, key)
			changed = true
		}
	}
	for key := range wanted {
		if _, ok := link.channels[key]; !ok {
			h.listeners.addChannel(Channel{Engine: engine, Key: key}, c)
			link.channels[key] = struct{}{}
			changed = true
		}
	}
	if changed {
		c.generations[engine]++
		link.generation, link.requested = c.generations[engine], false
		h.push(c, Subscribed{Engine: engine, Generation: link.generation})
	}
}

func (h *Hub[V]) stopEngine(c *Connection, engine sim.StateID) {
	h.dropLink(c, engine)
	h.push(c, Unsubscribed{Engine: engine})
}

func (h *Hub[V]) dropLink(c *Connection, engine sim.StateID) {
	link := c.links[engine]
	if link == nil {
		return
	}
	for key := range link.channels {
		h.listeners.removeChannel(Channel{Engine: engine, Key: key}, c)
	}
	h.listeners.removeEngine(engine, c)
	delete(c.links, engine)
}

func (h *Hub[V]) takeStateRequest(c *Connection, engine sim.StateID, generation, minTick uint64) {
	link := c.links[engine]
	switch {
	case c.isClosed():
		return
	case link == nil || link.generation != generation:
		h.push(c, StateRefused{Engine: engine, Generation: generation, Reason: ErrStaleGeneration})
		return
	case link.requested:
		return
	case minTick > h.lastTick[engine]+h.config.StateMaxTicksAhead:
		h.push(c, StateRefused{Engine: engine, Generation: generation, Reason: ErrTooFarAhead})
		return
	}
	link.requested = true
	h.states.add(stateJob[V]{
		connection: c, engine: engine, generation: generation, minTick: minTick,
		viewer:   h.config.Views.ViewerOf(h.claims.ClaimsOf(c.id)),
		deadline: time.Now().Add(h.config.StateWait), emitted: h.lastTick[engine],
	})
}

func (h *Hub[V]) push(c *Connection, d Delivery) {
	if !c.push(d) {
		h.overflowed = append(h.overflowed, c)
	}
}

func (h *Hub[V]) closeOverflowed() {
	for len(h.overflowed) > 0 {
		c := h.overflowed[0]
		h.overflowed = h.overflowed[1:]
		if !c.isClosed() {
			logging.Warn("a connection does not read and is closed", "connection", c.id)
		}
		h.closeConnection(c, ErrQueueFull)
	}
}

func (h *Hub[V]) closeConnection(c *Connection, reason error) {
	c.close(reason)
	delete(h.connections, c.id)
	for _, engine := range sortedEngines(c.links) {
		h.dropLink(c, engine)
	}
	h.claims.Release(c.id)
}

func sortedConnectionIDs(connections map[ConnectionID]*Connection) []ConnectionID {
	ids := make([]ConnectionID, 0, len(connections))
	for id := range connections {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func sortedEngines[T any](byEngine map[sim.StateID]T) []sim.StateID {
	engines := make([]sim.StateID, 0, len(byEngine))
	for engine := range byEngine {
		engines = append(engines, engine)
	}
	slices.Sort(engines)
	return engines
}

func orDefault[T comparable](value, fallback T) T {
	var zero T
	if value == zero {
		return fallback
	}
	return value
}
