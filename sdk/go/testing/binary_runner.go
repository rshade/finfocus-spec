// Copyright 2026 The FinFocus Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package testing

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	// DefaultBinaryStartupTimeout is the default wait for a plugin binary to announce
	// PORT=<n> on stdout and accept gRPC TCP connections.
	DefaultBinaryStartupTimeout = 10 * time.Second

	// DefaultBinaryShutdownTimeout is the default grace period after SIGTERM before
	// BinaryHarness escalates to SIGKILL.
	DefaultBinaryShutdownTimeout = 5 * time.Second

	// DefaultTCPDialTimeout is the default deadline applied by DialTCP when the caller's
	// context does not carry a deadline.
	DefaultTCPDialTimeout = 5 * time.Second

	minTCPPort             = 1
	maxTCPPort             = 65535
	decimalBase            = 10
	maxCapturedOutputBytes = 64 * 1024
	earlyExitWaitWindow    = 100 * time.Millisecond
	outputDrainTimeout     = time.Second
	maxPortLineBytes       = 64
	portAnnouncementPrefix = "PORT="
	loopbackHost           = "127.0.0.1"
)

var (
	// ErrNilConnection is returned when a nil grpc.ClientConnInterface is provided.
	ErrNilConnection = errors.New("grpc client connection is nil")

	// ErrEmptyAddress is returned when an empty or whitespace-only target address is provided.
	ErrEmptyAddress = errors.New("target address is empty")

	// ErrEmptyBinaryPath is returned when BinaryConfig.BinaryPath is empty or whitespace-only.
	ErrEmptyBinaryPath = errors.New("binary path is empty")

	// ErrInvalidPortAnnouncement is returned when plugin stdout does not begin with a valid PORT=<n> line.
	ErrInvalidPortAnnouncement = errors.New("invalid PORT announcement on stdout")

	// ErrStartupTimeout is returned when a plugin binary exceeds StartupTimeout before becoming ready.
	ErrStartupTimeout = errors.New("timed out waiting for plugin binary startup")

	// ErrBinaryExited is returned when a plugin binary terminates before becoming ready.
	ErrBinaryExited = errors.New("plugin binary exited before becoming ready")

	// ErrShutdownTimeout is returned when a plugin binary does not exit within ShutdownTimeout after SIGTERM.
	ErrShutdownTimeout = errors.New("timed out waiting for plugin binary graceful shutdown")

	// ErrUncleanShutdown is returned when a plugin binary exits with a non-zero status during Stop.
	ErrUncleanShutdown = errors.New("plugin binary exited uncleanly during shutdown")

	// ErrHarnessAlreadyStarted is returned when Start is called more than once on the same BinaryHarness.
	ErrHarnessAlreadyStarted = errors.New("binary harness has already been started")

	// ErrHarnessStopped is returned when Start is called after Stop, or when Stop ends a
	// Start that was still waiting for the plugin to become ready.
	ErrHarnessStopped = errors.New("binary harness has been stopped")
)

// BinaryConfig configures launching a compiled FinFocus plugin binary for black-box
// conformance testing using the PORT=<n> stdout startup protocol.
type BinaryConfig struct {
	// BinaryPath is the path to the executable plugin binary.
	BinaryPath string

	// Args are optional command-line arguments passed to the binary.
	Args []string

	// Env are additional environment variables in KEY=VALUE form appended to os.Environ().
	Env []string

	// Dir sets the working directory for the plugin binary when non-empty.
	Dir string

	// StartupTimeout bounds waiting for PORT=<n> and TCP gRPC readiness.
	// Values <= 0 use DefaultBinaryStartupTimeout.
	StartupTimeout time.Duration

	// ShutdownTimeout bounds waiting for graceful exit after SIGTERM.
	// Values <= 0 use DefaultBinaryShutdownTimeout.
	ShutdownTimeout time.Duration
}

// ParsePortAnnouncement parses the plugin startup stdout handshake line ("PORT=<n>")
// and returns the announced TCP port in [1, 65535].
func ParsePortAnnouncement(line string) (int, error) {
	trimmed := line
	if strings.HasSuffix(trimmed, "\n") {
		trimmed = strings.TrimSuffix(trimmed[:len(trimmed)-1], "\r")
	}
	if !strings.HasPrefix(trimmed, portAnnouncementPrefix) {
		return 0, fmt.Errorf(
			"%w: expected %q prefix in %q", ErrInvalidPortAnnouncement, portAnnouncementPrefix, trimmed,
		)
	}

	rawPort := trimmed[len(portAnnouncementPrefix):]
	if rawPort == "" || rawPort[0] == '0' {
		return 0, fmt.Errorf("%w: invalid port value in %q", ErrInvalidPortAnnouncement, trimmed)
	}

	port := 0
	for i := range len(rawPort) {
		ch := rawPort[i]
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("%w: non-digit port character in %q", ErrInvalidPortAnnouncement, trimmed)
		}
		port = port*decimalBase + int(ch-'0')
		if port > maxTCPPort {
			return 0, fmt.Errorf("%w: port out of range in %q", ErrInvalidPortAnnouncement, trimmed)
		}
	}

	if port < minTCPPort {
		return 0, fmt.Errorf("%w: port out of range in %q", ErrInvalidPortAnnouncement, trimmed)
	}
	return port, nil
}

// DialTCP opens an insecure gRPC client connection to address over TCP and waits for
// the connection to reach connectivity.Ready within ctx (or DefaultTCPDialTimeout if
// ctx carries no deadline).
func DialTCP(ctx context.Context, address string, dialOpts ...grpc.DialOption) (*grpc.ClientConn, error) {
	if strings.TrimSpace(address) == "" {
		return nil, ErrEmptyAddress
	}
	if ctx == nil {
		ctx = context.Background()
	}

	dialCtx := ctx
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		dialCtx, cancel = context.WithTimeout(ctx, DefaultTCPDialTimeout)
		defer cancel()
	}

	opts := make([]grpc.DialOption, 0, len(dialOpts)+1)
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	opts = append(opts, dialOpts...)

	conn, err := grpc.NewClient(address, opts...)
	if err != nil {
		return nil, fmt.Errorf("create gRPC TCP client for %q: %w", address, err)
	}

	if readyErr := waitForConnReady(dialCtx, conn); readyErr != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("connect to %q: %w", address, readyErr)
	}

	return conn, nil
}

func waitForConnReady(ctx context.Context, conn *grpc.ClientConn) error {
	conn.Connect()
	for {
		state := conn.GetState()
		switch state {
		case connectivity.Ready:
			return nil
		case connectivity.Shutdown:
			return errors.New("client connection shut down before becoming ready")
		case connectivity.Idle, connectivity.Connecting, connectivity.TransientFailure:
			if !conn.WaitForStateChange(ctx, state) {
				return fmt.Errorf("waiting for TCP readiness (last state %s): %w", state, ctx.Err())
			}
		}
	}
}

// RunConformanceOnAddress dials a running plugin at address over TCP and executes
// the conformance suite for level, returning the result.
func RunConformanceOnAddress(
	address string,
	level ConformanceLevel,
	opts ...ConformanceOption,
) (*ConformanceResult, error) {
	return RunConformanceOnAddressContext(context.Background(), address, level, opts...)
}

// RunConformanceOnAddressContext dials a running plugin at address over TCP using ctx
// as the dial context and executes the conformance suite for level.
func RunConformanceOnAddressContext(
	ctx context.Context,
	address string,
	level ConformanceLevel,
	opts ...ConformanceOption,
) (*ConformanceResult, error) {
	suite, err := buildConformanceSuite(level, opts...)
	if err != nil {
		return nil, err
	}

	conn, err := DialTCP(ctx, address)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = conn.Close()
	}()

	return suite.RunConn(conn)
}

// RunBinaryConformance launches a compiled plugin binary described by cfg, runs the
// conformance suite for level over loopback TCP, and stops the plugin cleanly.
func RunBinaryConformance(
	cfg BinaryConfig,
	level ConformanceLevel,
	opts ...ConformanceOption,
) (*ConformanceResult, error) {
	return RunBinaryConformanceContext(context.Background(), cfg, level, opts...)
}

// RunBinaryConformanceContext launches a compiled plugin binary described by cfg using
// ctx to bound startup, runs the conformance suite for level, and stops the binary.
func RunBinaryConformanceContext(
	ctx context.Context,
	cfg BinaryConfig,
	level ConformanceLevel,
	opts ...ConformanceOption,
) (*ConformanceResult, error) {
	suite, err := buildConformanceSuite(level, opts...)
	if err != nil {
		return nil, err
	}

	harness := NewBinaryHarness(cfg)
	if startErr := harness.Start(ctx); startErr != nil {
		return nil, startErr
	}

	result, runErr := suite.RunConn(harness.Conn())
	stopErr := harness.Stop()

	if runErr != nil {
		return nil, errors.Join(runErr, stopErr)
	}
	if stopErr != nil {
		return result, stopErr
	}
	return result, nil
}

// BinaryHarness manages the process lifecycle and gRPC TCP connection of a compiled
// plugin binary using the FinFocus PORT=<n> startup handshake protocol.
//
// On Unix the plugin runs in its own process group, so Stop also reaches processes
// started by a launcher (a shell script, npx) that does not exec the plugin.
type BinaryHarness struct {
	cfg BinaryConfig

	stopOnce sync.Once
	stopErr  error

	mu            sync.Mutex
	started       bool
	stopRequested bool
	startDone     chan struct{}
	cancelStart   context.CancelFunc
	proc          *pluginProcess
	exitErr       error
	stderrBuf     *boundedBuffer
	port          int
	address       string
	conn          *grpc.ClientConn
	client        pbc.CostSourceServiceClient
}

// pluginProcess is one launched plugin binary. cancel kills it (and on Unix its whole
// process group); done closes once cmd.Wait returns. The harness owns the read ends of
// the stdout and stderr pipes, so cmd.Wait cannot close them before they are drained;
// stdoutDone and stderrDone close at EOF.
type pluginProcess struct {
	cmd        *exec.Cmd
	cancel     context.CancelFunc
	done       chan struct{}
	stdout     *os.File
	stderr     *os.File
	stdoutDone chan struct{}
	stderrDone chan struct{}
}

// waitStderr waits up to timeout for the plugin's stderr to reach EOF.
func (p *pluginProcess) waitStderr(timeout time.Duration) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-p.stderrDone:
	case <-timer.C:
	}
}

// releaseOutput waits up to outputDrainTimeout for both pipes to reach EOF, then closes
// them, so a descendant that keeps a pipe open cannot hold the harness.
func (p *pluginProcess) releaseOutput() {
	timer := time.NewTimer(outputDrainTimeout)
	defer timer.Stop()
	for _, done := range []chan struct{}{p.stdoutDone, p.stderrDone} {
		select {
		case <-done:
		case <-timer.C:
		}
	}
	_ = p.stdout.Close()
	_ = p.stderr.Close()
}

// NewBinaryHarness constructs a new BinaryHarness for cfg. Call Start before
// accessing Conn, Client, Address, or Port, and always defer Stop.
func NewBinaryHarness(cfg BinaryConfig) *BinaryHarness {
	return &BinaryHarness{
		cfg:       cfg,
		stderrBuf: newBoundedBuffer(maxCapturedOutputBytes),
	}
}

// Start launches the plugin binary, waits for its PORT=<n> stdout announcement, and
// establishes a ready loopback gRPC client connection. ctx bounds startup only; once
// Start succeeds, the child remains running until Stop is called.
func (h *BinaryHarness) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	startupTimeout, shutdownTimeout := h.effectiveTimeouts()
	startCtx, cancelStart, done, err := h.beginStart(ctx, startupTimeout)
	if err != nil {
		return err
	}
	defer close(done)
	defer cancelStart()

	procCtx, procCancel := context.WithCancel(context.Background())
	proc, portCh, err := h.launchProcess(procCtx, procCancel)
	if err != nil {
		procCancel()
		return err
	}

	port, err := h.awaitPort(startCtx, portCh, proc)
	var addr string
	var conn *grpc.ClientConn
	if err == nil {
		addr = net.JoinHostPort(loopbackHost, strconv.Itoa(port))
		conn, err = h.dialBinaryConn(startCtx, addr, proc)
	}

	h.mu.Lock()
	stopRequested := h.stopRequested
	if err == nil && stopRequested {
		_ = conn.Close()
		err = ErrHarnessStopped
	}
	if err != nil {
		h.mu.Unlock()
		_ = h.shutdown(proc, shutdownTimeout)
		if stopRequested && !errors.Is(err, ErrHarnessStopped) {
			return fmt.Errorf("%w: %w", ErrHarnessStopped, err)
		}
		return err
	}
	h.proc = proc
	h.port = port
	h.address = addr
	h.conn = conn
	h.client = pbc.NewCostSourceServiceClient(conn)
	h.mu.Unlock()

	return nil
}

// Stop closes the gRPC client connection, sends SIGTERM for graceful shutdown, and
// escalates to SIGKILL after ShutdownTimeout. Stop is idempotent and safe to call
// even if Start was not called or failed. A Start still waiting for the plugin is
// canceled, and Stop returns once it has cleaned up; Start after Stop returns
// ErrHarnessStopped.
func (h *BinaryHarness) Stop() error {
	h.stopOnce.Do(func() {
		h.stopErr = h.stop()
	})
	return h.stopErr
}

func (h *BinaryHarness) stop() error {
	h.mu.Lock()
	h.stopRequested = true
	startDone := h.startDone
	if h.cancelStart != nil {
		h.cancelStart()
	}
	h.mu.Unlock()

	if startDone != nil {
		<-startDone
	}

	h.mu.Lock()
	proc := h.proc
	conn := h.conn
	h.mu.Unlock()
	if proc == nil {
		return nil
	}

	if conn != nil {
		_ = conn.Close()
	}
	_, shutdownTimeout := h.effectiveTimeouts()
	return h.shutdown(proc, shutdownTimeout)
}

// Conn returns the active gRPC client connection to the started plugin binary, or nil
// before Start succeeds.
func (h *BinaryHarness) Conn() *grpc.ClientConn {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.conn
}

// Client returns a CostSourceServiceClient bound to the started plugin binary, or nil
// before Start succeeds.
func (h *BinaryHarness) Client() pbc.CostSourceServiceClient {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.client
}

// Address returns the loopback host:port address announced by the plugin binary, or an
// empty string before Start succeeds.
func (h *BinaryHarness) Address() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.address
}

// Port returns the TCP port announced by the plugin binary, or 0 before Start succeeds.
func (h *BinaryHarness) Port() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.port
}

// Stderr returns up to 64 KiB of stderr output captured from the plugin binary.
func (h *BinaryHarness) Stderr() string {
	return h.stderrBuf.String()
}

func (h *BinaryHarness) effectiveTimeouts() (time.Duration, time.Duration) {
	startup := h.cfg.StartupTimeout
	if startup <= 0 {
		startup = DefaultBinaryStartupTimeout
	}
	shutdown := h.cfg.ShutdownTimeout
	if shutdown <= 0 {
		shutdown = DefaultBinaryShutdownTimeout
	}
	return startup, shutdown
}

// beginStart claims the harness for one Start and returns the startup context and its
// cancel, which Stop also holds, and a channel Start must close when it returns. The plugin itself
// runs under its own context, so the caller's startup deadline never kills a healthy
// plugin after Start returns.
func (h *BinaryHarness) beginStart(
	ctx context.Context, startupTimeout time.Duration,
) (context.Context, context.CancelFunc, chan struct{}, error) {
	if strings.TrimSpace(h.cfg.BinaryPath) == "" {
		return nil, nil, nil, ErrEmptyBinaryPath
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stopRequested {
		return nil, nil, nil, ErrHarnessStopped
	}
	if h.started {
		return nil, nil, nil, ErrHarnessAlreadyStarted
	}
	h.started = true

	startCtx, cancelStart := context.WithTimeout(ctx, startupTimeout)
	done := make(chan struct{})
	h.cancelStart = cancelStart
	h.startDone = done
	return startCtx, cancelStart, done, nil
}

type portResult struct {
	port int
	err  error
}

func (h *BinaryHarness) launchProcess(
	procCtx context.Context,
	procCancel context.CancelFunc,
) (*pluginProcess, <-chan portResult, error) {
	//nolint:gosec // Launching a caller-configured plugin binary is the explicit purpose of BinaryHarness.
	cmd := exec.CommandContext(procCtx, h.cfg.BinaryPath, h.cfg.Args...)
	configureProcess(cmd)
	if h.cfg.Dir != "" {
		cmd.Dir = h.cfg.Dir
	}
	if len(h.cfg.Env) > 0 {
		cmd.Env = append(os.Environ(), h.cfg.Env...)
	}

	// *os.File outputs are handed to the child directly: cmd.Wait neither copies nor
	// closes them, so stdout and stderr are read to EOF even after the plugin exits.
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		return nil, nil, fmt.Errorf("create stdout pipe: %w", err)
	}
	stderrR, stderrW, err := os.Pipe()
	if err != nil {
		_, _ = stdoutR.Close(), stdoutW.Close()
		return nil, nil, fmt.Errorf("create stderr pipe: %w", err)
	}
	cmd.Stdout = stdoutW
	cmd.Stderr = stderrW

	startErr := cmd.Start()
	_, _ = stdoutW.Close(), stderrW.Close()
	if startErr != nil {
		_, _ = stdoutR.Close(), stderrR.Close()
		return nil, nil, fmt.Errorf("start plugin binary %q: %w", h.cfg.BinaryPath, startErr)
	}

	proc := &pluginProcess{
		cmd:        cmd,
		cancel:     procCancel,
		done:       make(chan struct{}),
		stdout:     stdoutR,
		stderr:     stderrR,
		stdoutDone: make(chan struct{}),
		stderrDone: make(chan struct{}),
	}

	go func() {
		defer close(proc.stderrDone)
		_, _ = io.Copy(h.stderrBuf, stderrR)
	}()

	portCh := make(chan portResult, 1)
	go func() {
		defer close(proc.stdoutDone)
		readAndDrainStdout(stdoutR, portCh)
	}()

	go func() {
		waitErr := cmd.Wait()
		h.mu.Lock()
		h.exitErr = waitErr
		h.mu.Unlock()
		close(proc.done)
	}()

	return proc, portCh, nil
}

func readAndDrainStdout(stdout io.Reader, portCh chan<- portResult) {
	reader := bufio.NewReaderSize(stdout, maxPortLineBytes)
	raw, readErr := reader.ReadSlice('\n')
	line := string(raw)
	switch {
	case errors.Is(readErr, bufio.ErrBufferFull):
		portCh <- portResult{err: fmt.Errorf("%w: first stdout line is longer than %d bytes",
			ErrInvalidPortAnnouncement, maxPortLineBytes)}
	case readErr != nil && line == "":
		portCh <- portResult{err: fmt.Errorf("%w: failed reading stdout line: %w", ErrInvalidPortAnnouncement, readErr)}
	default:
		port, parseErr := ParsePortAnnouncement(line)
		portCh <- portResult{port: port, err: parseErr}
	}
	// Keep draining stdout until EOF so noisy plugins cannot deadlock on full pipe buffers.
	_, _ = io.Copy(io.Discard, reader)
}

func (h *BinaryHarness) awaitPort(
	startCtx context.Context,
	portCh <-chan portResult,
	proc *pluginProcess,
) (int, error) {
	select {
	case res := <-portCh:
		if res.err != nil {
			return 0, h.decorateStartupPortError(res.err, proc)
		}
		return res.port, nil
	case <-proc.done:
		return 0, h.earlyExitError(proc, nil)
	case <-startCtx.Done():
		return 0, fmt.Errorf("%w: %w (stderr=%q)", ErrStartupTimeout, startCtx.Err(), h.Stderr())
	}
}

func (h *BinaryHarness) decorateStartupPortError(readErr error, proc *pluginProcess) error {
	// If stdout hit EOF, wait briefly for cmd.Wait() to record any early process exit.
	if errors.Is(readErr, io.EOF) {
		timer := time.NewTimer(earlyExitWaitWindow)
		defer timer.Stop()
		select {
		case <-proc.done:
			return h.earlyExitError(proc, readErr)
		case <-timer.C:
		}
	}
	return fmt.Errorf("%w (stderr=%q)", readErr, h.Stderr())
}

func (h *BinaryHarness) dialBinaryConn(
	startCtx context.Context,
	addr string,
	proc *pluginProcess,
) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create gRPC TCP client for %q: %w", addr, err)
	}

	waitCtx, cancelWait := context.WithCancel(startCtx)
	defer cancelWait()
	go func() {
		select {
		case <-proc.done:
			cancelWait()
		case <-waitCtx.Done():
		}
	}()

	if waitErr := waitForConnReady(waitCtx, conn); waitErr != nil {
		_ = conn.Close()
		select {
		case <-proc.done:
			return nil, h.earlyExitError(proc, waitErr)
		default:
		}
		if startCtx.Err() != nil {
			return nil, fmt.Errorf("%w waiting for TCP readiness at %q: %w (stderr=%q)",
				ErrStartupTimeout, addr, startCtx.Err(), h.Stderr())
		}
		return nil, fmt.Errorf("connect to plugin binary at %q: %w (stderr=%q)", addr, waitErr, h.Stderr())
	}

	return conn, nil
}

func (h *BinaryHarness) earlyExitError(proc *pluginProcess, cause error) error {
	proc.waitStderr(earlyExitWaitWindow)
	exitErr := h.processExitErr()
	stderr := h.Stderr()
	switch {
	case exitErr != nil && cause != nil:
		return fmt.Errorf("%w (%w; cause=%w; stderr=%q)", ErrBinaryExited, exitErr, cause, stderr)
	case exitErr != nil:
		return fmt.Errorf("%w (%w; stderr=%q)", ErrBinaryExited, exitErr, stderr)
	case cause != nil:
		return fmt.Errorf("%w (cause=%w; stderr=%q)", ErrBinaryExited, cause, stderr)
	default:
		return fmt.Errorf("%w (stderr=%q)", ErrBinaryExited, stderr)
	}
}

func (h *BinaryHarness) processExitErr() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.exitErr
}

// shutdown sends SIGTERM to the plugin (its process group on Unix), waits up to timeout
// for the plugin and anything it started to exit, then kills what remains.
func (h *BinaryHarness) shutdown(proc *pluginProcess, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	forcedKill := false

	if sigErr := terminateProcess(proc.cmd); sigErr != nil && !errors.Is(sigErr, os.ErrProcessDone) {
		// Signal failed (e.g., a platform without SIGTERM); kill instead.
		proc.cancel()
		forcedKill = true
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-proc.done:
	case <-timer.C:
		// Kill explicitly: if cmd.Wait already returned, canceling the command context
		// no longer reaches the process group.
		_ = killProcess(proc.cmd)
		proc.cancel()
		<-proc.done
		awaitProcessGroupExit(proc.cmd, time.Now())
		proc.releaseOutput()
		return fmt.Errorf("%w after %s (stderr=%q)", ErrShutdownTimeout, timeout, h.Stderr())
	}

	if killedStragglers := awaitProcessGroupExit(proc.cmd, deadline); killedStragglers {
		proc.cancel()
		proc.releaseOutput()
		return fmt.Errorf("%w after %s: processes started by the plugin outlived it (stderr=%q)",
			ErrShutdownTimeout, timeout, h.Stderr())
	}

	proc.cancel()
	proc.releaseOutput()

	if exitErr := h.processExitErr(); exitErr != nil && !forcedKill {
		return uncleanShutdownError(exitErr, h.Stderr())
	}
	return nil
}

func uncleanShutdownError(exitErr error, stderr string) error {
	var procErr *exec.ExitError
	if errors.As(exitErr, &procErr) && procErr.ExitCode() == -1 {
		return fmt.Errorf("%w: %w; the plugin was ended by the signal, so it likely has no SIGTERM "+
			"handler that stops the server and exits 0 (stderr=%q)", ErrUncleanShutdown, exitErr, stderr)
	}
	return fmt.Errorf("%w: %w (stderr=%q)", ErrUncleanShutdown, exitErr, stderr)
}

// boundedBuffer is a thread-safe writer storing up to limit bytes and discarding the rest.
type boundedBuffer struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func newBoundedBuffer(limit int) *boundedBuffer {
	return &boundedBuffer{limit: limit}
}

// Write appends p up to the configured capacity, discarding additional bytes.
func (b *boundedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if remaining := b.limit - b.buf.Len(); remaining > 0 {
		if len(p) > remaining {
			_, _ = b.buf.Write(p[:remaining])
			b.truncated = true
		} else {
			_, _ = b.buf.Write(p)
		}
	} else if len(p) > 0 {
		b.truncated = true
	}

	return len(p), nil
}

// String returns the captured buffer contents, noting truncation if the cap was reached.
func (b *boundedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.truncated {
		return b.buf.String() + "\n... [truncated]"
	}
	return b.buf.String()
}
