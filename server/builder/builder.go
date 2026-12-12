package builder

/*
	Sliver Implant Framework
	Copyright (C) 2022  Bishop Fox

	This program is free software: you can redistribute it and/or modify
	it under the terms of the GNU General Public License as published by
	the Free Software Foundation, either version 3 of the License, or
	(at your option) any later version.

	This program is distributed in the hope that it will be useful,
	but WITHOUT ANY WARRANTY; without even the implied warranty of
	MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
	GNU General Public License for more details.

	You should have received a copy of the GNU General Public License
	along with this program.  If not, see <https://www.gnu.org/licenses/>.
*/

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	consts "github.com/bishopfox/sliver/client/constants"
	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"github.com/bishopfox/sliver/server/db"
	"github.com/bishopfox/sliver/server/db/models"
	"github.com/bishopfox/sliver/server/encoders"
	"github.com/bishopfox/sliver/server/generate"
	"github.com/bishopfox/sliver/server/log"
	"google.golang.org/grpc"
)

var (
	builderLog = log.NamedLogger("builder", "sliver")
)

type Config struct {
	GOOSs   []string
	GOARCHs []string
	Formats []clientpb.OutputFormat
}

// Tunables, kept as vars so tests can shrink the intervals.
var (
	// Liveness probes double as NAT keepalive: they push real frames over the
	// gRPC connection so idle TCP mappings are not silently dropped, and they
	// detect half-open connections that gRPC itself will not notice.
	livenessInterval = 60 * time.Second
	livenessTimeout  = 15 * time.Second

	reconnectMinBackoff = 1 * time.Second
	reconnectMaxBackoff = 30 * time.Second
)

// ConnectFunc dials the teamserver and returns a fresh RPC client/connection.
// It is used to re-establish the multiplayer connection after a disconnect.
// A nil ConnectFunc means the existing connection is reused (grpc-go will
// reconnect the underlying transport on its own).
type ConnectFunc func() (rpcpb.SliverRPCClient, *grpc.ClientConn, error)

type Builder struct {
	externalBuilder *clientpb.Builder
	mutex           *sync.Mutex
	connect         ConnectFunc

	connMu sync.RWMutex
	rpc    rpcpb.SliverRPCClient
	ln     *grpc.ClientConn

	stopOnce sync.Once
	stopCh   chan struct{}
	done     chan struct{}
	started  atomic.Bool
}

func NewBuilder(config *clientpb.Builder, m *sync.Mutex, rpc rpcpb.SliverRPCClient, ln *grpc.ClientConn) *Builder {
	return NewBuilderWithConnect(config, m, rpc, ln, nil)
}

// NewBuilderWithConnect creates a builder that can re-dial the teamserver when
// the event stream is lost. connect may be nil, in which case reconnects reuse
// the existing gRPC connection.
func NewBuilderWithConnect(config *clientpb.Builder, m *sync.Mutex, rpc rpcpb.SliverRPCClient, ln *grpc.ClientConn, connect ConnectFunc) *Builder {
	return &Builder{
		externalBuilder: config,
		mutex:           m,
		connect:         connect,
		rpc:             rpc,
		ln:              ln,
		stopCh:          make(chan struct{}),
		done:            make(chan struct{}),
	}
}

// Start - main entry point for the builder. Blocks until the builder is
// stopped; the event stream is re-established automatically if it drops.
func (b *Builder) Start() {
	if b.started.Swap(true) {
		builderLog.Warnf("Builder %s already started", b.externalBuilder.Name)
		return
	}
	builderLog.Infof("Attempting to register builder: %s", b.externalBuilder.Name)
	events := make(chan *clientpb.Event, 8)
	go b.eventLoop(events)

	for event := range events {
		go b.handleBuildEvent(event)
	}
	builderLog.Infof("Builder %s event loop exited", b.externalBuilder.Name)
}

// Stop closes the multiplayer connection and waits for the event loop to exit.
func (b *Builder) Stop() {
	builderLog.Infof("Stopping builder %s", b.externalBuilder.Name)
	b.stopOnce.Do(func() {
		close(b.stopCh)
	})

	// Closing the connection unblocks a pending Recv() immediately instead of
	// waiting for TCP keepalive to notice the connection is gone.
	b.closeConn()

	if !b.started.Load() {
		return
	}
	select {
	case <-b.done:
	case <-time.After(5 * time.Second):
		builderLog.Warnf("Timed out waiting for builder %s to stop", b.externalBuilder.Name)
	}
}

func (b *Builder) stopped() bool {
	select {
	case <-b.stopCh:
		return true
	default:
		return false
	}
}

func (b *Builder) currentRPC() rpcpb.SliverRPCClient {
	b.connMu.RLock()
	defer b.connMu.RUnlock()
	return b.rpc
}

func (b *Builder) setConn(rpc rpcpb.SliverRPCClient, ln *grpc.ClientConn) {
	b.connMu.Lock()
	b.rpc = rpc
	b.ln = ln
	b.connMu.Unlock()
}

func (b *Builder) closeConn() {
	b.connMu.Lock()
	ln := b.ln
	b.connMu.Unlock()
	if ln != nil {
		_ = ln.Close()
	}
}

// eventLoop keeps the build event stream alive. Whenever the stream is lost
// (idle NAT timeout, network change, teamserver restart, ...) it re-dials and
// re-registers, with jittered exponential backoff.
func (b *Builder) eventLoop(events chan<- *clientpb.Event) {
	defer close(b.done)
	defer close(events)

	backoff := reconnectMinBackoff
	attempt := 0
	for {
		if b.stopped() {
			return
		}

		if attempt > 0 && !b.sleep(backoff) {
			return
		}
		attempt++

		// The connection created at startup is reused for the first attempt;
		// every later attempt gets a fresh one so a dead transport (or a stale
		// WireGuard wrapper) is not reused.
		if attempt > 1 && !b.redial() {
			backoff = nextBackoff(backoff)
			continue
		}
		if b.stopped() {
			b.closeConn()
			return
		}

		rpc := b.currentRPC()
		if rpc == nil {
			backoff = nextBackoff(backoff)
			continue
		}

		stream, err := rpc.BuilderRegister(context.Background(), b.externalBuilder)
		if err != nil {
			builderLog.Errorf("failed to register builder: %s", err)
			backoff = nextBackoff(backoff)
			continue
		}

		builderLog.Infof("Builder %s registered, listening for build events", b.externalBuilder.Name)
		backoff = reconnectMinBackoff

		if !b.recvEvents(stream, events) {
			return
		}
		builderLog.Warnf("Builder event stream lost, reconnecting ...")
	}
}

// redial replaces the current connection with a new one. Builders created
// without a ConnectFunc keep using the existing gRPC connection, which grpc-go
// re-establishes on its own.
func (b *Builder) redial() bool {
	readRPC := b.currentRPC()
	b.connMu.RLock()
	connect := b.connect
	b.connMu.RUnlock()

	if connect == nil {
		return readRPC != nil
	}

	newRPC, newLn, err := connect()
	if err != nil {
		builderLog.Errorf("failed to reconnect to server: %s", err)
		return false
	}

	oldLn := b.ln
	b.setConn(newRPC, newLn)
	if oldLn != nil {
		_ = oldLn.Close()
	}
	builderLog.Infof("Reconnected to server as builder %s", b.externalBuilder.Name)
	return true
}

func (b *Builder) sleep(d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-b.stopCh:
		return false
	case <-timer.C:
		return true
	}
}

func nextBackoff(current time.Duration) time.Duration {
	next := current * 2
	if next > reconnectMaxBackoff {
		next = reconnectMaxBackoff
	}
	// +/- 20% jitter so a fleet of builders does not reconnect in lockstep.
	jitter := time.Duration(rand.Int63n(int64(next)/5+1)) - next/10
	return next + jitter
}

// recvEvents forwards external build events until the stream fails. Returns
// false when the builder is stopping, true when a reconnect is warranted.
func (b *Builder) recvEvents(stream rpcpb.SliverRPC_BuilderRegisterClient, events chan<- *clientpb.Event) bool {
	probeDone := make(chan struct{})
	go b.livenessProbe(probeDone)
	defer close(probeDone)

	for {
		select {
		case <-b.stopCh:
			return false
		default:
		}

		event, err := stream.Recv()
		if b.stopped() {
			return false
		}
		if err != nil || event == nil {
			if err != nil && err != io.EOF {
				builderLog.Errorf("builder event stream closed: %s", err)
			} else {
				builderLog.Errorf("builder event stream closed")
			}
			return true
		}

		if event.EventType != consts.ExternalBuildEvent {
			builderLog.Debugf("Ignore event (%s)", event.EventType)
			continue
		}

		select {
		case events <- event:
		case <-b.stopCh:
			return false
		}
	}
}

// livenessProbe periodically issues a cheap unary RPC. It keeps the NAT
// mapping warm during long idle periods and, unlike a TCP read timeout, detects
// a dead peer within one probe interval. When the peer is gone the connection
// is closed so the blocked Recv() returns and the reconnect loop takes over.
func (b *Builder) livenessProbe(done <-chan struct{}) {
	ticker := time.NewTicker(livenessInterval)
	defer ticker.Stop()

	for {
		select {
		case <-b.stopCh:
			return
		case <-done:
			return
		case <-ticker.C:
		}

		rpc := b.currentRPC()
		if rpc == nil {
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), livenessTimeout)
		_, err := rpc.GetVersion(ctx, &commonpb.Empty{})
		cancel()
		if err != nil {
			builderLog.Warnf("Liveness probe failed (%s), recycling connection", err)
			b.closeConn()
			return
		}
	}
}

// handleBuildEvent - Handle an individual build event
func (b *Builder) handleBuildEvent(event *clientpb.Event) {
	rpc := b.currentRPC()
	if rpc == nil {
		builderLog.Errorf("no active connection, dropping build event")
		return
	}

	parts := strings.Split(string(event.Data), ":")
	if len(parts) < 2 {
		builderLog.Errorf("Invalid build event data '%s'", event.Data)
		return
	}
	builderName := strings.Join(parts[:len(parts)-1], ":")
	if builderName != b.externalBuilder.Name {
		builderLog.Debugf("This build event is for someone else (%s), ignoring", builderName)
		return
	}

	implantBuildID := parts[1]
	builderLog.Infof("Build event for implant build id: %s", implantBuildID)
	extConfig, err := rpc.GenerateExternalGetBuildConfig(context.Background(), &clientpb.ImplantBuild{
		ID:   implantBuildID,
		Name: b.externalBuilder.Name,
	})
	if err != nil {
		builderLog.Errorf("Failed to get build config: %s", err)
		rpc.BuilderTrigger(context.Background(), &clientpb.Event{
			EventType: consts.ExternalBuildFailedEvent,
			Data:      []byte(fmt.Sprintf("%s:%s", implantBuildID, err.Error())),
		})
		return
	}
	if extConfig == nil {
		builderLog.Errorf("nil extConfig")
		rpc.BuilderTrigger(context.Background(), &clientpb.Event{
			EventType: consts.ExternalBuildFailedEvent,
			Data:      []byte(fmt.Sprintf("%s:%s", implantBuildID, "nil external config")),
		})
		return
	}
	if !isSupportedTarget(b.externalBuilder.Targets, extConfig.Config) {
		builderLog.Warnf("Skipping event, unsupported target %s:%s/%s", extConfig.Config.Format, extConfig.Config.GOOS, extConfig.Config.GOARCH)
		rpc.BuilderTrigger(context.Background(), &clientpb.Event{
			EventType: consts.ExternalBuildFailedEvent,
			Data: []byte(
				fmt.Sprintf("%s:%s", implantBuildID, fmt.Sprintf("unsupported target %s:%s/%s", extConfig.Config.Format, extConfig.Config.GOOS, extConfig.Config.GOARCH)),
			),
		})
		return
	}
	if extConfig.Config.TemplateName != "sliver" {
		builderLog.Warnf("Reject event, unsupported template '%s'", extConfig.Config.TemplateName)
		rpc.BuilderTrigger(context.Background(), &clientpb.Event{
			EventType: consts.ExternalBuildFailedEvent,
			Data:      []byte(fmt.Sprintf("%s:%s", implantBuildID, "Unsupported template")),
		})
		return
	}

	extModel := models.ImplantConfigFromProtobuf(extConfig.Config)

	builderLog.Infof("Building %s for %s/%s (format: %s)", extConfig.Build.Name, extConfig.Config.GOOS, extConfig.Config.GOARCH, extConfig.Config.Format)
	builderLog.Infof("    [c2] mtls:%t wg:%t http/s:%t dns:%t", extModel.IncludeMTLS, extModel.IncludeWG, extModel.IncludeHTTP, extModel.IncludeDNS)
	builderLog.Infof("[pivots] tcp:%t named-pipe:%t", extModel.IncludeTCP, extModel.IncludeNamePipe)

	rpc.BuilderTrigger(context.Background(), &clientpb.Event{
		EventType: consts.AcknowledgeBuildEvent,
		Data:      []byte(implantBuildID),
	})

	httpC2Config, err := db.LoadHTTPC2ConfigByName(extConfig.Config.HTTPC2ConfigName)
	if err != nil {
		builderLog.Errorf("Failed to load c2 config: %s", err)
		rpc.BuilderTrigger(context.Background(), &clientpb.Event{
			EventType: consts.ExternalBuildFailedEvent,
			Data:      []byte(fmt.Sprintf("%s:%s", implantBuildID, err.Error())),
		})
		return
	}
	encoders.Base32EncoderID = extConfig.Encoders["base32"]
	encoders.Base58EncoderID = extConfig.Encoders["base58"]
	encoders.Base64EncoderID = extConfig.Encoders["base64"]
	encoders.EnglishEncoderID = extConfig.Encoders["english"]
	encoders.GzipEncoderID = extConfig.Encoders["gzip"]
	encoders.HexEncoderID = extConfig.Encoders["hex"]
	encoders.PNGEncoderID = extConfig.Encoders["png"]

	var fPath string
	switch extConfig.Config.Format {
	case clientpb.OutputFormat_SERVICE:
		fallthrough
	case clientpb.OutputFormat_EXECUTABLE:
		b.mutex.Lock()
		fPath, err = generate.SliverExecutable(extConfig.Build.Name, extConfig.Build, extConfig.Config, httpC2Config.ImplantConfig)
		b.mutex.Unlock()
	case clientpb.OutputFormat_SHARED_LIB:
		b.mutex.Lock()
		fPath, err = generate.SliverSharedLibrary(extConfig.Build.Name, extConfig.Build, extConfig.Config, httpC2Config.ImplantConfig)
		b.mutex.Unlock()
	case clientpb.OutputFormat_GO_ARCHIVE:
		b.mutex.Lock()
		fPath, err = generate.SliverArchive(extConfig.Build.Name, extConfig.Build, extConfig.Config, httpC2Config.ImplantConfig)
		b.mutex.Unlock()
	case clientpb.OutputFormat_SHELLCODE:
		b.mutex.Lock()
		fPath, err = generate.SliverShellcode(extConfig.Build.Name, extConfig.Build, extConfig.Config, httpC2Config.ImplantConfig)
		b.mutex.Unlock()
	default:
		builderLog.Errorf("invalid output format: %s", extConfig.Config.Format)
		rpc.BuilderTrigger(context.Background(), &clientpb.Event{
			EventType: consts.ExternalBuildFailedEvent,
			Data:      []byte(fmt.Sprintf("%s:%s", implantBuildID, err)),
		})
		return
	}
	if err != nil {
		builderLog.Errorf("Failed to generate sliver: %s", err)
		rpc.BuilderTrigger(context.Background(), &clientpb.Event{
			EventType: consts.ExternalBuildFailedEvent,
			Data:      []byte(fmt.Sprintf("%s:%s", implantBuildID, err.Error())),
		})
		return
	}
	builderLog.Infof("Build completed successfully: %s", fPath)

	data, err := os.ReadFile(fPath)
	if err != nil {
		builderLog.Errorf("Failed to read generated sliver: %s", err)
		rpc.BuilderTrigger(context.Background(), &clientpb.Event{
			EventType: consts.ExternalBuildFailedEvent,
			Data:      []byte(fmt.Sprintf("%s:%s", implantBuildID, err.Error())),
		})
		return
	}

	fileName := filepath.Base(extConfig.Build.Name) + extConfig.Config.Extension

	builderLog.Infof("Uploading '%s' to server ...", extConfig.Build.Name)
	_, err = rpc.GenerateExternalSaveBuild(context.Background(), &clientpb.ExternalImplantBinary{
		Name:           b.externalBuilder.Name,
		ImplantBuildID: extConfig.Build.ID,
		File: &commonpb.File{
			Name: fileName,
			Data: data,
		},
	})
	if err != nil {
		builderLog.Errorf("Failed to save build: %s", err)
		rpc.BuilderTrigger(context.Background(), &clientpb.Event{
			EventType: consts.ExternalBuildFailedEvent,
			Data:      []byte(fmt.Sprintf("%s:%s", implantBuildID, err.Error())),
		})
		return
	}
	rpc.BuilderTrigger(context.Background(), &clientpb.Event{
		EventType: consts.ExternalBuildCompletedEvent,
		Data:      []byte(fmt.Sprintf("%s:%s", implantBuildID, extConfig.Build.Name)),
	})
	builderLog.Infof("All done, built and saved %s", fileName)
}

func isSupportedTarget(targets []*clientpb.CompilerTarget, config *clientpb.ImplantConfig) bool {
	for _, target := range targets {
		if target.GOOS == config.GOOS && target.GOARCH == config.GOARCH {
			return true
		}
	}
	return false
}
