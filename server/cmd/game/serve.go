package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/journal/checkpoint"
	"github.com/huykingsofm/project-b/platform/journal/eventlog"
	"github.com/huykingsofm/project-b/platform/journal/replay"
	"github.com/huykingsofm/project-b/platform/runtime/cluster"
	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/engine"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/adapters/authsqlite"
	"github.com/huykingsofm/project-b/server/adapters/clockgamecluster"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame"
	"github.com/huykingsofm/project-b/server/adapters/deliverygame/protobufencoder"
	"github.com/huykingsofm/project-b/server/adapters/deliverygamecluster"
	"github.com/huykingsofm/project-b/server/adapters/gatewaygame"
	"github.com/huykingsofm/project-b/server/adapters/gatewaygamecluster"
	"github.com/huykingsofm/project-b/server/game"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/server/game/worldfile"
	"github.com/huykingsofm/project-b/server/gateway"
	"github.com/huykingsofm/project-b/server/service/auth"
	"github.com/huykingsofm/project-b/shared/logging"
)

const (
	// queueSize is how many commands wait for an engine, the one queue of the engines that can be
	// full: it is what the clients send.
	queueSize = 256
	// closeFramesTime is how long the server waits, when it stops, for the close frames to reach
	// the clients before it stops the engines.
	closeFramesTime = 300 * time.Millisecond
	// clockSyncPeriod is how often the engines are sent the real time again, besides when the
	// server starts
	clockSyncPeriod = time.Hour
)

// logs is what the cluster writes to, and how it is made.
type logs struct {
	dir        string
	options    engine.Options
	checkpoint *checkpoint.FileWriter
	eventLog   *eventlog.FileLog
	result     *replay.Result
}

// openLogs makes the writers of the event log and of the checkpoints under the directory, after
// the cluster that is there, if any, has been replayed: no log may be open for writing while it is.
func openLogs(o options, options engine.Options) (*logs, error) {
	l := &logs{dir: o.dir, options: options}
	if err := os.MkdirAll(o.dir, 0o755); err != nil {
		return nil, err
	}
	engines, err := eventlog.Engines(o.dir)
	if err != nil {
		return nil, fmt.Errorf("the directory %s cannot be read: %w", o.dir, err)
	}
	if len(engines) > 0 {
		logging.Info("the cluster is made again from its logs",
			"dir", o.dir, "engines", len(engines))
		if l.result, err = replay.Recover(o.dir, l.options); err != nil {
			return nil, fmt.Errorf("the cluster cannot be made again from its replay, a log of "+
				"another build is not replayed: remove %s (make cleanup removes ./.tmp): %w",
				o.dir, err)
		}
	} else {
		logging.Info("a new cluster is made", "dir", o.dir)
	}
	l.checkpoint = checkpoint.NewFileWriter(o.dir, 64)
	l.options.CheckpointWriter = l.checkpoint
	l.eventLog = eventlog.NewFileLog(o.dir, eventlog.FileLogOptions{
		Seed: o.seed, SegmentBytes: 32 << 20, SyncEvery: time.Second, BacklogWarnAt: 64,
	})
	l.options.EventLog = l.eventLog
	return l, nil
}

// makeCluster is the cluster of the replay, ready to run, or a new one with the world of the file.
func (logs *logs) makeCluster(
	file *worldfile.File, configStore *config.Store,
) (*cluster.Cluster, error) {
	env := engine.NewEnvironment(logs.options)
	if logs.result != nil {
		c, err := logs.result.Handover(env, configStore)
		if err != nil {
			return nil, fmt.Errorf("the cluster cannot go on from its replay: remove %s (make "+
				"cleanup removes ./.tmp): %w", logs.dir, err)
		}
		return c, nil
	}
	orchestrator, err := cluster.NewOrchestrator(logs.dir, configStore)
	if err != nil {
		return nil, fmt.Errorf("the orchestrator cannot be made: %w", err)
	}
	c, err := cluster.NewCluster(env, orchestrator, nil)
	if err != nil {
		return nil, fmt.Errorf("the cluster cannot be made: %w", err)
	}
	if err := file.Make(c); err != nil {
		return nil, fmt.Errorf("the world of the file cannot be made: %w", err)
	}
	return c, nil
}

// close ends the writers, which writes what they hold.
func (logs *logs) close() {
	logs.checkpoint.Close()
	if err := logs.eventLog.Close(); err != nil {
		logging.Error("the event log could not be written", "err", err)
	}
}

// serve makes the cluster (new, or again from the logs), connects the delivery and the gateway to
// it, and runs them until the context ends or one of them fails. It calls announce with the address
// when the server takes connections. It stops in the order that loses nothing: it takes no new
// connection, closes the ones it has, stops the engines, then the hub, and closes the logs.
func serve(ctx context.Context, o options, announce func(addr string)) error {
	codecs, engines, err := game.NewCodecsAndEngines()
	if err != nil {
		return fmt.Errorf("the codecs of the game cannot be made: %w", err)
	}
	file, err := worldfile.Load(o.world)
	if err != nil {
		return err
	}
	if err := file.CheckConfig(); err != nil {
		return err
	}
	configStore, err := config.NewStore(file.ConfigDocument())
	if err != nil {
		return fmt.Errorf("the config of the world file: %w", err)
	}
	// the accounts are opened before the logs, which make the directory of the cluster
	if err := os.MkdirAll(filepath.Dir(o.accountsDatabase), 0o755); err != nil {
		return err
	}
	accountsStore, err := authsqlite.Open(o.accountsDatabase)
	if err != nil {
		return err
	}
	defer closeAccounts(accountsStore)
	accounts := auth.New(accountsStore, auth.Options{AllowTemporary: o.allowsTemporaryAccounts()})
	store := stable.NewStateStore()
	directory := deliverygame.NewCharacterDirectory()
	characterCommands := deliverygamecluster.NewCharacterCommandSender()
	released := deliverygame.NewReleasedCharacterSender(
		directory, characterCommands, gameAccounts{service: accounts},
	)
	encoder := protobufencoder.Encoder{
		ItemKinds: action.ItemKinds(),
		ContentThings: append(action.ContentThings(configStore.Snapshot()),
			worldfile.FormContentThings()...),
	}
	deliveryGame := deliverygame.NewGame(worldfile.WorldID, directory, encoder, released)
	hub, err := delivery.NewHub(delivery.HubConfig[state.Tags]{
		Tags: deliveryGame, ClaimObserver: deliveryGame, Subscriptions: deliveryGame,
		Routes: deliveryGame, EventEncoder: deliveryGame, Views: deliveryGame,
		LatestCopySource: store,
	})
	if err != nil {
		return fmt.Errorf("the delivery cannot be made: %w", err)
	}
	released.SetClaimHolders(hub)

	logs, err := openLogs(o, engine.Options{
		Seed: o.seed, QueueSize: queueSize, Codecs: codecs, Engines: engines, Emitter: hub,
		StableStore: store, InitialConfig: configStore.Current().Snapshot,
	})
	if err != nil {
		return err
	}
	defer logs.close()
	theCluster, err := logs.makeCluster(file, configStore)
	if err != nil {
		return err
	}
	commands := gatewaygamecluster.NewCommandSender(worldfile.WorldID)
	characterCommands.SetCluster(theCluster)
	commands.SetCluster(theCluster)
	if err := settleWhoWasPlayed(store, directory, released, accounts); err != nil {
		return err
	}
	// no connection holds a temporary account at the start, and their characters were removed above
	if err := accounts.ForgetEveryTemporary(); err != nil {
		return err
	}

	// the limits are told to the clients by the gateway and kept by the game, so they are set once
	const maxMovePoints, maxTextBytes = 512, 200
	gatewayServer := gateway.New(
		gateway.Config{
			CommandWindow: o.tick, PublicConfig: configStore.Current().Snapshot.PublicTexts(),
			MaxMovePoints: maxMovePoints, MaxTextBytes: maxTextBytes,
		}, hub, accounts,
		gatewaygame.New(directory, commands, accounts, gatewaygame.Config{
			MaxMovePoints: maxMovePoints, MaxTextBytes: maxTextBytes,
			LookCount:  action.PlayerLookCount(configStore.Snapshot()),
			StartZones: action.PlayerStartZones(configStore.Snapshot()),
		}),
	)
	mux := http.NewServeMux()
	mux.Handle("/ws", gatewayServer)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	listener, err := net.Listen("tcp", o.addr)
	if err != nil {
		return err
	}
	return runUntilDone(ctx, o, announce, listener, mux, hub, gatewayServer, theCluster)
}

// runUntilDone runs the hub, the gateway, the HTTP server and the cluster, and stops them in order.
func runUntilDone(
	ctx context.Context, o options, announce func(addr string), listener net.Listener,
	handler http.Handler, hub *delivery.Hub[state.Tags], gatewayServer *gateway.Server,
	theCluster *cluster.Cluster,
) error {
	hubContext, stopHub := context.WithCancel(context.Background())
	defer stopHub()
	hubDone := make(chan struct{})
	go func() {
		defer close(hubDone)
		hub.Run(hubContext)
	}()
	gatewayContext, stopGateway := context.WithCancel(context.Background())
	defer stopGateway()
	gatewayDone := make(chan struct{})
	go func() {
		defer close(gatewayDone)
		gatewayServer.Run(gatewayContext)
	}()
	clusterContext, stopCluster := context.WithCancel(context.Background())
	defer stopCluster()
	clusterResult := make(chan error, 1)
	go func() { clusterResult <- theCluster.Run(clusterContext, o.tick) }()
	go clockgamecluster.NewClockSyncer(theCluster, time.Now).Run(clusterContext, clockSyncPeriod)
	httpServer := &http.Server{Handler: handler}
	httpResult := make(chan error, 1)
	go func() { httpResult <- httpServer.Serve(listener) }()
	announce(listener.Addr().String())

	var failure error
	clusterStopped := false
	select {
	case <-ctx.Done():
	case failure = <-clusterResult:
		clusterStopped = true
	case err := <-httpResult:
		if !errors.Is(err, http.ErrServerClosed) {
			failure = err
		}
	}
	httpServer.Close() // no new connection; the WebSockets are not its any more
	stopGateway()
	<-gatewayDone
	time.Sleep(closeFramesTime)
	stopCluster()
	if !clusterStopped {
		if err := <-clusterResult; err != nil && failure == nil {
			failure = err
		}
	}
	stopHub()
	<-hubDone
	return failure
}

// settleWhoWasPlayed reads who plays whom and where each character is from the copies of the
// engines that a cluster made again published, and, since no connection holds any player now,
// removes the character that a person played in a zonelayer or hides it, by the kind of its
// account. Each player is linked to its character again in the accounts, in case the server
// stopped before the link was written.
func settleWhoWasPlayed(
	store *stable.StateStore, directory *deliverygame.CharacterDirectory,
	released *deliverygame.ReleasedCharacterSender, accounts *auth.Service,
) error {
	world, ok := store.LatestCopy(worldfile.WorldID).(*worldstate.State)
	if !ok {
		return errors.New("the world published no copy of its state")
	}
	var zoneLayerIDs []sim.StateID
	for _, zoneID := range world.ZoneIDs() {
		zone, ok := store.LatestCopy(zoneID).(*zonestate.State)
		if !ok {
			return fmt.Errorf("the zone %v published no copy of its state", zoneID)
		}
		for zoneLayerID := range zone.ZoneLayerSlots() {
			zoneLayerIDs = append(zoneLayerIDs, zoneLayerID)
		}
	}
	for _, player := range world.PlayerIDs() {
		character, _ := world.CharacterOfPlayer(player)
		err := accounts.LinkCharacter(auth.PlayerID(player), auth.CharacterID(character))
		if err != nil {
			return err
		}
	}
	played := directory.LoadFromCopies(store, worldfile.WorldID, zoneLayerIDs)
	released.SettlePlayedCharacters(played)
	return nil
}

// closeAccounts closes the database of the accounts, and logs an error.
func closeAccounts(store *authsqlite.Store) {
	if err := store.Close(); err != nil {
		logging.Error("game: the accounts were not closed", "err", err)
	}
}
