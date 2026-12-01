package delivery

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/shared/channels"
	"github.com/huykingsofm/project-b/shared/logging"
)

// HubConfig is what a Hub is made of: the ports of the game, where the published copies of the
// engines are read, and the limits. A limit that is zero takes the value in the comment.
type HubConfig[V any] struct {
	// Tags keeps what is true of the things that connections hold
	Tags TagTracker
	// ClaimObserver is told when a connection lets go of its claims
	ClaimObserver ClaimObserver
	// Subscriptions says what a connection subscribes to
	Subscriptions SubscriptionMaker
	// Routes says which channels an event goes to
	Routes EventRouter
	// EventEncoder writes an event as bytes
	EventEncoder EventEncoder
	// Views makes the state of an engine that a connection asks for
	Views ViewBuilder[V]
	// LatestCopySource is where the published copies of the engines are read: the StateStore of the
	// cluster
	LatestCopySource stable.LatestCopySource

	// QueueSize is how many frames wait for a connection that does not read, before it is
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
	config HubConfig[V]
	claims *ClaimTable
	inbox  *channels.Unbounded[func()]
	states *stateServer[V]
	nextID atomic.Uint64

	// owned by the goroutine of Run
	connections map[ConnectionID]*Connection
	subscribers *subscribers
	lastTick    map[sim.StateID]uint64
	// seen is the events of the tick that a connection has been given, while its blocks are joined
	seen eventSet
}

// NewHub makes a hub. It returns an error when a port of the game is missing.
func NewHub[V any](config HubConfig[V]) (*Hub[V], error) {
	if config.Tags == nil || config.ClaimObserver == nil || config.Subscriptions == nil ||
		config.Routes == nil || config.EventEncoder == nil || config.Views == nil ||
		config.LatestCopySource == nil {
		return nil, errors.New("delivery: a hub needs every port of the game and the copies")
	}
	config.QueueSize = withDefault(config.QueueSize, 256)
	config.BacklogWarnAt = withDefault(config.BacklogWarnAt, 100000)
	config.WarnEvery = withDefault(config.WarnEvery, 10*time.Second)
	config.StateEvery = withDefault(config.StateEvery, 10*time.Millisecond)
	config.StateBuildsPerRound = withDefault(config.StateBuildsPerRound, 64)
	config.StateWait = withDefault(config.StateWait, 5*time.Second)
	config.StateMaxTicksAhead = withDefault(config.StateMaxTicksAhead, 10)
	config.CopyLagWarnTicks = withDefault(config.CopyLagWarnTicks, 10)
	h := &Hub[V]{
		config:      config,
		claims:      NewClaimTable(),
		inbox:       channels.NewUnbounded[func()](),
		connections: map[ConnectionID]*Connection{},
		subscribers: newSubscribers(),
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
		h.runSteps(batch)
	}
	h.inbox.Close()
	h.runSteps(h.inbox.TakeNow())
	for _, id := range slices.Sorted(maps.Keys(h.connections)) {
		h.closeConnection(h.connections[id], ErrHubStopped, nil)
	}
	wg.Wait()
}

// Emit is what an engine gives its events to, at every tick, with no events as well. It never
// waits.
func (h *Hub[V]) Emit(from sim.StateID, tick uint64, events []sim.Event) {
	h.inbox.Send(func() { h.fanOut(from, tick, events) })
}

// EngineRetired tells the hub that an engine ended and will emit no more (an engine tells the
// emitter that has this method when it retires): the connections that subscribed to it are told
// UnsubscribedFrame, and the game forgets what it kept about it.
func (h *Hub[V]) EngineRetired(engine sim.StateID) {
	h.inbox.Send(func() { h.forgetRetiredEngine(engine) })
}

// Open makes a connection, which subscribes to what the game says an empty one subscribes to. A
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
// subscribing for it.
func (h *Hub[V]) Close(c *Connection) {
	c.close(ErrConnectionClosed)
	releasedBefore := h.claims.Release(c.id)
	h.inbox.Send(func() { h.closeConnection(c, ErrConnectionClosed, releasedBefore) })
}

// Takeover gives the claims to the connection, and from the next event of the stream on it
// subscribes to what the game says those claims subscribe to. A claim that another connection holds
// is taken from it, and that connection is closed with ErrReplaced; the game is told nothing of the
// claims that were taken, since they were never free, and is told of the others that the older
// connection held. It returns an error that wraps ErrClaimKindHeld and changes nothing when the
// connection would hold two claims of one kind, and ErrHubStopped when the hub has stopped.
func (h *Hub[V]) Takeover(c *Connection, claims []ClaimKey) error {
	replaced, err := h.claims.Take(c.id, claims)
	if err != nil {
		return err
	}
	if !h.inbox.Send(func() {
		h.closeReplaced(replaced)
		h.refresh(c)
	}) {
		h.claims.Release(c.id)
		return ErrHubStopped
	}
	return nil
}

// Holder returns the connection that holds the claim.
func (h *Hub[V]) Holder(claim ClaimKey) (ConnectionID, bool) { return h.claims.Holder(claim) }

// RequestState asks for the state of an engine for the connection, at the tick given or later, of
// the generation the connection was told. What comes back is a StateReadyFrame or a
// StateRefusedFrame in the queue of the connection. A repeated request for the same generation is
// ignored.
func (h *Hub[V]) RequestState(c *Connection, engine sim.StateID, generation, minTick uint64) {
	h.inbox.Send(func() { h.takeStateRequest(c, engine, generation, minTick) })
}

// WaitUntilCaughtUp returns when everything that was sent to the hub before the call has been
// handled; Run must be running. Only a test uses it, to know that the hub has caught up.
func (h *Hub[V]) WaitUntilCaughtUp() {
	handled := make(chan struct{})
	if h.inbox.Send(func() { close(handled) }) {
		<-handled
	}
}

// Backlog is how many events, claims and requests wait to be handled.
func (h *Hub[V]) Backlog() int { return h.inbox.Backlog() }

// runSteps runs the steps in order.
func (h *Hub[V]) runSteps(steps []func()) {
	for _, step := range steps {
		step()
	}
}

func (h *Hub[V]) fanOut(from sim.StateID, tick uint64, events []sim.Event) {
	h.lastTick[from] = tick
	toSend := map[*Connection][]*Block{}
	for _, block := range h.buildBlocks(from, tick, events) {
		for _, c := range h.subscribers.ofChannel[block.Channel] {
			toSend[c] = append(toSend[c], block)
		}
	}
	for _, c := range h.subscribers.ofEngine[from] {
		blocks := toSend[c]
		if len(blocks) > 1 {
			blocks = h.withoutRepeats(blocks, len(events))
		}
		h.give(c, TickFrame{
			Engine: from, Tick: tick, Generation: c.links[from].generation, Blocks: blocks,
		})
	}
	h.followTags(from, events)
}

// withoutRepeats is the blocks of one connection with each event in the frame once: an event that
// goes to several channels that the connection subscribes to (an entity that touches several cells)
// is in the first block that has it, and left out of the others. A block that holds no event of an
// earlier one stays the one that every other connection is given; an emptied block is dropped.
func (h *Hub[V]) withoutRepeats(blocks []*Block, events int) []*Block {
	h.seen.reset(events)
	kept := make([]*Block, 0, len(blocks))
	for _, block := range blocks {
		if block = block.withoutSeen(&h.seen); block.Count > 0 {
			kept = append(kept, block)
		}
	}
	return kept
}

// buildBlocks makes one block for each channel that has an event and a connection that subscribes
// to it. An event is encoded once, however many channels it has, and not at all when no connection
// subscribes to any.
func (h *Hub[V]) buildBlocks(from sim.StateID, tick uint64, events []sim.Event) []*Block {
	var blocks []*Block
	index := map[Channel]*Block{}
	for i, event := range events {
		var entry []byte
		isEncoded := false
		for _, key := range h.config.Routes.Resolve(from, event) {
			channel := Channel{Engine: from, Key: key}
			if len(h.subscribers.ofChannel[channel]) == 0 {
				continue
			}
			if !isEncoded {
				entry, isEncoded = h.config.EventEncoder.EncodeEvent(from, uint32(i), event), true
			}
			if len(entry) == 0 {
				break
			}
			block := index[channel]
			if block == nil {
				block = &Block{Channel: channel, Tick: tick}
				index[channel] = block
				blocks = append(blocks, block)
			}
			block.add(uint32(i), entry)
		}
	}
	return blocks
}

// followTags lets the game take the events into its tags, and makes the connections that hold what
// changed subscribe to what they should from the next event of the stream.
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

// dropEngine ends the subscribing of every connection to an engine that retired, and lets the game
// forget it.
func (h *Hub[V]) forgetRetiredEngine(engine sim.StateID) {
	for _, c := range slices.Clone(h.subscribers.ofEngine[engine]) {
		h.unsubscribeFromEngine(c, engine)
	}
	delete(h.lastTick, engine)
	h.refreshClaimHolders(h.config.Tags.ApplyEngineRetirement(engine))
}

// refreshClaimHolders makes the connections that hold the claims subscribe to what they should.
func (h *Hub[V]) refreshClaimHolders(claims []ClaimKey) {
	for _, claim := range claims {
		if id, ok := h.claims.Holder(claim); ok {
			if c := h.connections[id]; c != nil {
				h.refresh(c)
			}
		}
	}
}

// refresh makes the connection subscribe to what the game says its claims subscribe to: it starts
// the channels it did not subscribe to and stops the ones it should not, for each engine in turn.
func (h *Hub[V]) refresh(c *Connection) {
	if c.isClosed() {
		return
	}
	newSubscription := map[sim.StateID]map[ChannelKey]struct{}{}
	for _, channel := range h.config.Subscriptions.ChannelsOf(h.claims.ClaimsOf(c.id)) {
		if newSubscription[channel.Engine] == nil {
			newSubscription[channel.Engine] = map[ChannelKey]struct{}{}
		}
		newSubscription[channel.Engine][channel.Key] = struct{}{}
	}
	for _, engine := range slices.Sorted(maps.Keys(c.links)) {
		if _, ok := newSubscription[engine]; !ok {
			h.unsubscribeFromEngine(c, engine)
		}
	}
	for _, engine := range slices.Sorted(maps.Keys(newSubscription)) {
		h.setSubscriptionsInEngine(c, engine, newSubscription[engine])
	}
}

// setSubscriptionsInEngine makes the channels that the connection subscribes to in the engine the
// wanted ones. When it starts with the engine, or a channel starts or stops, it is a new generation
// and the connection is told: the events of a channel change the state of the engine, so what a
// client has of it is not enough for the channels it subscribes to now.
func (h *Hub[V]) setSubscriptionsInEngine(
	c *Connection, engine sim.StateID, wanted map[ChannelKey]struct{},
) {
	link := c.links[engine]
	changed := false
	if link == nil {
		link = &engineLink{channels: map[ChannelKey]struct{}{}}
		c.links[engine] = link
		h.subscribers.addEngine(engine, c)
		changed = true
	}
	for key := range link.channels {
		if _, ok := wanted[key]; !ok {
			h.subscribers.removeChannel(Channel{Engine: engine, Key: key}, c)
			delete(link.channels, key)
			changed = true
		}
	}
	for key := range wanted {
		if _, ok := link.channels[key]; !ok {
			h.subscribers.addChannel(Channel{Engine: engine, Key: key}, c)
			link.channels[key] = struct{}{}
			changed = true
		}
	}
	if changed {
		c.generations[engine]++
		link.generation, link.requested = c.generations[engine], false
		h.give(c, SubscribedFrame{Engine: engine, Generation: link.generation})
	}
}

func (h *Hub[V]) unsubscribeFromEngine(c *Connection, engine sim.StateID) {
	h.forgetLink(c, engine)
	h.give(c, UnsubscribedFrame{Engine: engine})
}

func (h *Hub[V]) forgetLink(c *Connection, engine sim.StateID) {
	link := c.links[engine]
	if link == nil {
		return
	}
	for key := range link.channels {
		h.subscribers.removeChannel(Channel{Engine: engine, Key: key}, c)
	}
	h.subscribers.removeEngine(engine, c)
	delete(c.links, engine)
}

func (h *Hub[V]) takeStateRequest(c *Connection, engine sim.StateID, generation, minTick uint64) {
	link := c.links[engine]
	switch {
	case c.isClosed():
		return
	case link == nil || link.generation != generation:
		h.give(c, StateRefusedFrame{
			Engine: engine, Generation: generation, Reason: ErrStaleGeneration,
		})
		return
	case link.requested:
		return
	case minTick > h.lastTick[engine]+h.config.StateMaxTicksAhead:
		h.give(c, StateRefusedFrame{Engine: engine, Generation: generation, Reason: ErrTooFarAhead})
		return
	}
	link.requested = true
	h.states.add(stateJob[V]{
		connection: c, engine: engine, generation: generation, minTick: minTick,
		viewer:   h.config.Views.ViewerOf(h.claims.ClaimsOf(c.id)),
		deadline: time.Now().Add(h.config.StateWait), emitted: h.lastTick[engine],
	})
}

// give puts a frame in the queue of the connection without waiting. A connection that does not read
// is closed at once, and the hub drops what it holds, on its goroutine.
func (h *Hub[V]) give(c *Connection, f Frame) {
	if c.offer(f) {
		logging.Warn("a connection does not read and is closed", "connection", c.id)
		h.inbox.Send(func() { h.closeConnection(c, ErrQueueFull, nil) })
	}
}

// closeReplaced closes the connections that lost a claim to a newer one. The claims that they still
// hold are freed, and the game is told of them.
func (h *Hub[V]) closeReplaced(ids []ConnectionID) {
	for _, id := range ids {
		if older, ok := h.connections[id]; ok {
			h.closeConnection(older, ErrReplaced, nil)
		}
	}
}

// closeConnection ends the connection and frees what it held. The claims that it held before are
// given, since a close that is asked for frees them at once, and the game is told of all of them,
// except when the hub stops.
func (h *Hub[V]) closeConnection(c *Connection, reason error, releasedBefore []ClaimKey) {
	c.close(reason)
	delete(h.connections, c.id)
	for _, engine := range slices.Sorted(maps.Keys(c.links)) {
		h.forgetLink(c, engine)
	}
	released := append(releasedBefore, h.claims.Release(c.id)...)
	if reason != ErrHubStopped && len(released) > 0 {
		h.config.ClaimObserver.ClaimsReleased(released)
	}
}

// withDefault is the value, or the fallback when the value is the zero value of its type.
func withDefault[T comparable](value, fallback T) T {
	var zero T
	if value == zero {
		return fallback
	}
	return value
}
