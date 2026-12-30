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

//nolint:testpackage // Exercises unexported runCLI test seam for refresh-data and init contract.
package pluginsdk

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	ax "github.com/rshade/ax-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRefreshDataRegistration(t *testing.T) {
	t.Parallel()

	t.Run("not registered when nil", func(t *testing.T) {
		t.Parallel()

		cfg := testServeConfig(&mockPlugin{name: "no-refresh"}, "v1.0.0")
		var stdout, stderr bytes.Buffer
		code := runCLI(context.Background(), cfg, []string{"refresh-data"}, &stdout, &stderr, bytes.NewReader(nil))

		assert.NotEqual(t, ax.ExitSuccess, code)
		assert.Contains(t, stderr.String(), "unknown command")
		assert.NotContains(t, stdout.String(), "PORT=")
	})

	t.Run("registered and succeeds when set", func(t *testing.T) {
		t.Parallel()

		var called atomic.Bool
		cfg := testServeConfig(&mockPlugin{name: "with-refresh"}, "v1.0.0")
		cfg.Commands = map[Command]CommandFunc{CommandRefreshData: func(context.Context) error {
			called.Store(true)
			return nil
		}}

		var stdout, stderr bytes.Buffer
		code := runCLI(context.Background(), cfg, []string{"refresh-data"}, &stdout, &stderr, bytes.NewReader(nil))

		require.Equal(t, ax.ExitSuccess, code, "stderr=%s", stderr.String())
		assert.True(t, called.Load())
		assert.NotContains(t, stdout.String(), "PORT=")
	})

	t.Run("plain error is internal_error with exit 1", func(t *testing.T) {
		t.Parallel()

		cfg := testServeConfig(&mockPlugin{name: "fail-refresh"}, "v1.0.0")
		cfg.Commands = map[Command]CommandFunc{CommandRefreshData: func(context.Context) error {
			return errors.New("network unreachable")
		}}

		var stdout, stderr bytes.Buffer
		code := runCLI(context.Background(), cfg, []string{"refresh-data"}, &stdout, &stderr, bytes.NewReader(nil))

		assert.Equal(t, ax.ExitInternal, code)
		assert.Empty(t, stdout.String())

		var got ax.Error
		require.NoError(t, json.Unmarshal(stderr.Bytes(), &got))
		assert.Equal(t, errCodeInternal, got.ErrorCode)
		assert.Equal(t, "network unreachable", got.Message)
	})

	t.Run("cancelling context cancels hook and exits non-zero", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		started := make(chan struct{})
		cfg := testServeConfig(&mockPlugin{name: "cancel-refresh"}, "v1.0.0")
		cfg.Commands = map[Command]CommandFunc{CommandRefreshData: func(hookCtx context.Context) error {
			close(started)
			<-hookCtx.Done()
			return hookCtx.Err()
		}}

		var stdout, stderr syncBuffer
		done := make(chan int, 1)
		go func() {
			done <- runCLI(ctx, cfg, []string{"refresh-data"}, &stdout, &stderr, bytes.NewReader(nil))
		}()

		<-started
		cancel()

		select {
		case code := <-done:
			assert.NotEqual(t, ax.ExitSuccess, code)
			assert.NotContains(t, stdout.String(), "PORT=")
		case <-time.After(3 * time.Second):
			t.Fatal("refresh-data did not exit after context cancel")
		}
	})
}

// Not parallel: the signals reach the whole test process and would cancel any
// Serve call that another test is running at the same time.
func TestRefreshDataSignalsCancelHook(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("os.Process.Signal cannot send these signals on Windows")
	}

	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			// Keeps an unhandled signal from killing the test binary.
			guard := make(chan os.Signal, 1)
			signal.Notify(guard, sig)
			defer signal.Stop(guard)

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()

			self, err := os.FindProcess(os.Getpid())
			require.NoError(t, err)

			var signalErr, hookErr error
			cfg := testServeConfig(&mockPlugin{name: "signal-refresh"}, "v1.0.0")
			cfg.Commands = map[Command]CommandFunc{CommandRefreshData: func(hookCtx context.Context) error {
				signalErr = self.Signal(sig)
				<-hookCtx.Done()
				hookErr = hookCtx.Err()
				return hookErr
			}}

			var stdout, stderr bytes.Buffer
			code := runCLI(ctx, cfg, []string{"refresh-data"}, &stdout, &stderr, bytes.NewReader(nil))

			require.NoError(t, signalErr)
			require.ErrorIs(t, hookErr, context.Canceled, "the signal, not the deadline, must end the hook")
			assert.Equal(t, ax.ExitInternal, code)
			assert.Empty(t, stdout.String())
		})
	}
}

func TestRefreshDataDryRunSkipsHook(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"refresh-data", "--dry-run"},
		{"--dry-run", "refresh-data"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()

			var called atomic.Bool
			cfg := testServeConfig(&mockPlugin{name: "preview-refresh"}, "v1.0.0")
			cfg.Commands = map[Command]CommandFunc{CommandRefreshData: func(context.Context) error {
				called.Store(true)
				return nil
			}}

			var stdout, stderr bytes.Buffer
			code := runCLI(context.Background(), cfg, args, &stdout, &stderr, bytes.NewReader(nil))

			require.Equal(t, ax.ExitSuccess, code, "stderr=%s", stderr.String())
			assert.False(t, called.Load(), "--dry-run must not run the refresh hook")

			var envelope ax.Envelope[map[string]string]
			require.NoError(t, json.Unmarshal(stdout.Bytes(), &envelope))
			assert.Equal(t, map[string]string{"action": "refresh-data", "plugin": pluginCLIName(cfg)}, envelope.Data)
		})
	}
}

func TestRefreshDataKeepsStructuredHookError(t *testing.T) {
	t.Parallel()

	hookErr := ax.NewError(context.Background(), "auth_error", "login required",
		ax.WithErrorExitCode(ax.ExitAuth),
		ax.WithActionableFix("sign in and retry"),
	)

	for _, tc := range []struct {
		name        string
		err         error
		wantMessage string
	}{
		{name: "direct", err: hookErr, wantMessage: "login required"},
		{name: "wrapped", err: fmt.Errorf("download prices: %w", hookErr), wantMessage: "download prices: login required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := testServeConfig(&mockPlugin{name: "auth-refresh"}, "v1.0.0")
			cfg.Commands = map[Command]CommandFunc{
				CommandRefreshData: func(context.Context) error { return tc.err },
			}

			var stdout, stderr bytes.Buffer
			code := runCLI(context.Background(), cfg, []string{"refresh-data"}, &stdout, &stderr, bytes.NewReader(nil))

			assert.Equal(t, ax.ExitAuth, code)
			assert.Empty(t, stdout.String())

			var got ax.Error
			require.NoError(t, json.Unmarshal(stderr.Bytes(), &got))
			assert.Equal(t, "auth_error", got.ErrorCode)
			assert.Equal(t, tc.wantMessage, got.Message)
			assert.Equal(t, "sign in and retry", got.ActionableFix)
			assert.Equal(t, "login required", hookErr.Message, "the plugin's error must not be mutated")
		})
	}
}

func TestCancelledCommandReturningNilExitsNonZero(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := testServeConfig(&mockPlugin{name: "clean-cancel"}, "v1.0.0")
	cfg.Commands = map[Command]CommandFunc{CommandRefreshData: func(hookCtx context.Context) error {
		cancel()
		<-hookCtx.Done()
		return nil
	}}

	var stdout, stderr bytes.Buffer
	code := runCLI(ctx, cfg, []string{"refresh-data"}, &stdout, &stderr, bytes.NewReader(nil))

	assert.Equal(t, ax.ExitInternal, code)
	assert.Contains(t, stderr.String(), context.Canceled.Error())
}

func TestInvalidCommandsFailEveryLaunch(t *testing.T) {
	t.Parallel()

	noop := func(context.Context) error { return nil }
	for _, tc := range []struct {
		name     string
		commands map[Command]CommandFunc
		want     string
	}{
		{
			name:     "unknown",
			commands: map[Command]CommandFunc{CommandRefreshData: noop, "warm-cache": noop},
			want:     `ServeConfig.Commands has unknown command "warm-cache"`,
		},
		{
			name:     "built-in",
			commands: map[Command]CommandFunc{CommandRefreshData: noop, "info": noop},
			want:     `ServeConfig.Commands has unknown command "info"`,
		},
		{
			name:     "nil function",
			commands: map[Command]CommandFunc{CommandRefreshData: nil},
			want:     `ServeConfig.Commands["refresh-data"] has a nil function`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := testServeConfig(&mockPlugin{name: "bad-commands"}, "v1.0.0")
			cfg.Commands = tc.commands

			for _, args := range [][]string{{"serve"}, {"info"}} {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				var stdout, stderr bytes.Buffer
				code := runCLI(ctx, cfg, args, &stdout, &stderr, bytes.NewReader(nil))
				cancel()

				assert.Equal(t, ax.ExitValidation, code, "args=%v", args)
				assert.Empty(t, stdout.String(), "args=%v", args)
				var got ax.Error
				require.NoError(t, json.Unmarshal(stderr.Bytes(), &got))
				assert.Equal(t, errCodeValidation, got.ErrorCode)
				assert.Equal(t, tc.want, got.Message)
			}
		})
	}
}

func TestInfoListsCommands(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		commands  map[Command]CommandFunc
		wantJSON  string
		wantHuman string
	}{
		{name: "none", wantJSON: `"commands":[]`, wantHuman: "commands: \n"},
		{
			name: "refresh-data",
			commands: map[Command]CommandFunc{
				CommandRefreshData: func(context.Context) error { return nil },
			},
			wantJSON:  `"commands":["refresh-data"]`,
			wantHuman: "commands: refresh-data\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := testServeConfig(&mockPlugin{name: "info-commands"}, "v1.0.0")
			cfg.Commands = tc.commands

			for format, want := range map[string]string{"json": tc.wantJSON, "human": tc.wantHuman} {
				var stdout, stderr bytes.Buffer
				code := runCLI(
					context.Background(), cfg, []string{"info", "--format=" + format},
					&stdout, &stderr, bytes.NewReader(nil),
				)
				require.Equal(t, ax.ExitSuccess, code, "stderr=%s", stderr.String())
				assert.Contains(t, stdout.String(), want)
			}
		})
	}
}

func TestNonServingCommandsSkipPrepareServe(t *testing.T) {
	t.Parallel()

	var prepareCalls atomic.Int32
	info := NewPluginInfo("missing-data-plugin", "v1.0.0",
		WithProviders("gcp"),
		WithMetadata("manifest_author", "Example Author"),
		WithMetadata("manifest_description", "Tests missing data commands"),
		WithMetadata("manifest_installation_method", "binary"),
	)
	cfg := ServeConfig{
		Plugin:     &cliDryRunPlugin{mockPlugin: mockPlugin{name: "missing-data-plugin"}},
		PluginInfo: info,
		PrepareServe: func(context.Context) error {
			prepareCalls.Add(1)
			return ErrDataMissing
		},
		Commands: map[Command]CommandFunc{
			CommandRefreshData: func(context.Context) error { return nil },
		},
	}

	commands := [][]string{
		{"info", "--format=json"},
		{"manifest", "--format=json"},
		{"validate-config", "--format=json"},
		{"refresh-data"},
		{"refresh-data", "--dry-run"},
		{"dry-run", "--provider", "custom", "--resource-type", "vm", "--format=json"},
		{"serve", "--dry-run"},
	}

	for _, args := range commands {
		var stdout, stderr bytes.Buffer
		code := runCLI(context.Background(), cfg, args, &stdout, &stderr, bytes.NewReader(nil))
		require.Equal(t, ax.ExitSuccess, code, "args=%v stderr=%s", args, stderr.String())
		assert.NotContains(t, stdout.String(), "PORT=", "args=%v", args)
	}
	assert.Zero(t, prepareCalls.Load(), "non-serving commands must not call PrepareServe")
}

func TestPrepareServeErrorsReachTheHost(t *testing.T) {
	t.Parallel()

	authErr := ax.NewError(context.Background(), "auth_error", "login required",
		ax.WithErrorExitCode(ax.ExitAuth),
		ax.WithActionableFix("sign in and retry"),
	)
	missingWithHint := ax.NewError(context.Background(), "no_prices", "no price files",
		ax.WithErrorCause(ErrDataMissing),
		ax.WithActionableFix("run refresh-data"),
	)

	for _, tc := range []struct {
		name     string
		err      error
		wantExit int
		wantCode string
		wantFix  string
	}{
		{name: "plain", err: errors.New("cache is corrupt"), wantExit: ax.ExitInternal, wantCode: errCodeInternal},
		{
			name:     "cancelled sub-context without a signal",
			err:      fmt.Errorf("load prices: %w", context.Canceled),
			wantExit: ax.ExitInternal,
			wantCode: errCodeInternal,
		},
		{
			name:     "data missing joined with cancelled",
			err:      errors.Join(ErrDataMissing, context.Canceled),
			wantExit: ExitDataMissing,
			wantCode: errCodeDataMissing,
		},
		{
			name:     "structured",
			err:      authErr,
			wantExit: ax.ExitAuth,
			wantCode: "auth_error",
			wantFix:  "sign in and retry",
		},
		{
			name:     "structured data missing",
			err:      missingWithHint,
			wantExit: ExitDataMissing,
			wantCode: errCodeDataMissing,
			wantFix:  "run refresh-data",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := testServeConfig(&mockPlugin{name: "failing-prepare"}, "v1.0.0")
			cfg.PrepareServe = func(context.Context) error { return tc.err }

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			var stdout, stderr bytes.Buffer
			code := runCLI(ctx, cfg, []string{"serve"}, &stdout, &stderr, bytes.NewReader(nil))

			assert.Equal(t, tc.wantExit, code)
			assert.Empty(t, stdout.String())
			var got ax.Error
			require.NoError(t, json.Unmarshal(stderr.Bytes(), &got), "stderr=%s", stderr.String())
			assert.Equal(t, tc.wantCode, got.ErrorCode)
			assert.Equal(t, tc.err.Error(), got.Message)
			assert.Equal(t, tc.wantFix, got.ActionableFix)
			assert.Equal(t, pluginCLIName(cfg), got.Tool)
			assert.Equal(t, "v1.0.0", got.Version)
		})
	}
}

func TestCancelDuringPrepareServeAnnouncesNoPort(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := testServeConfig(&mockPlugin{name: "cancelled-prepare"}, "v1.0.0")
	cfg.PrepareServe = func(hookCtx context.Context) error {
		cancel()
		<-hookCtx.Done()
		return nil
	}

	var stdout, stderr bytes.Buffer
	code := runCLI(ctx, cfg, []string{"serve"}, &stdout, &stderr, bytes.NewReader(nil))

	assert.Equal(t, ax.ExitSuccess, code, "stderr=%s", stderr.String())
	assert.Empty(t, stdout.String())
}

func TestStructuredCancelDuringShutdownIsClean(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := testServeConfig(&mockPlugin{name: "interrupted-prepare"}, "v1.0.0")
	cfg.PrepareServe = func(hookCtx context.Context) error {
		cancel()
		<-hookCtx.Done()
		return ax.NewError(hookCtx, "network_error", "load prices interrupted",
			ax.WithErrorExitCode(ax.ExitNetwork), ax.WithErrorCause(hookCtx.Err()))
	}

	var stdout, stderr bytes.Buffer
	code := runCLI(ctx, cfg, []string{"serve"}, &stdout, &stderr, bytes.NewReader(nil))

	assert.Equal(t, ax.ExitSuccess, code, "a requested shutdown is not a failure")
	assert.Empty(t, stdout.String())
	assert.Empty(t, stderr.String())
}

func TestDataMissingWinsOverShutdown(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := testServeConfig(&mockPlugin{name: "missing-and-cancelled"}, "v1.0.0")
	cfg.PrepareServe = func(hookCtx context.Context) error {
		cancel()
		<-hookCtx.Done()
		return errors.Join(ErrDataMissing, hookCtx.Err())
	}

	var stdout, stderr bytes.Buffer
	code := runCLI(ctx, cfg, []string{"serve"}, &stdout, &stderr, bytes.NewReader(nil))

	assert.Equal(t, ExitDataMissing, code)
	assert.Empty(t, stdout.String())
	assert.Contains(t, stderr.String(), errCodeDataMissing)
}

func TestRefreshDataRejectsArguments(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"refresh-data", "help"},
		{"refresh-data", "--", "--dry-run"},
	} {
		var called atomic.Bool
		cfg := testServeConfig(&mockPlugin{name: "extra-args"}, "v1.0.0")
		cfg.Commands = map[Command]CommandFunc{CommandRefreshData: func(context.Context) error {
			called.Store(true)
			return nil
		}}

		var stdout, stderr bytes.Buffer
		code := runCLI(context.Background(), cfg, args, &stdout, &stderr, bytes.NewReader(nil))

		assert.NotEqual(t, ax.ExitSuccess, code, "args=%v", args)
		assert.False(t, called.Load(), "args=%v", args)
	}
}

func TestSecondSignalStopsStuckCommand(t *testing.T) {
	const childEnv = "FINFOCUS_TEST_STUCK_COMMAND"
	if os.Getenv(childEnv) != "" {
		cfg := testServeConfig(&mockPlugin{name: "stuck"}, "v1.0.0")
		cfg.Commands = map[Command]CommandFunc{CommandRefreshData: func(ctx context.Context) error {
			fmt.Fprintln(os.Stderr, "started")
			<-ctx.Done()
			fmt.Fprintln(os.Stderr, "ignoring cancel")
			time.Sleep(10 * time.Second)
			return nil
		}}
		os.Exit(runCLI(context.Background(), cfg, []string{"refresh-data"}, os.Stdout, os.Stderr, os.Stdin))
	}
	if runtime.GOOS == "windows" {
		t.Skip("os.Process.Signal cannot send SIGTERM on Windows")
	}
	t.Parallel()

	var stderr syncBuffer
	child := exec.Command(os.Args[0], "-test.run=^TestSecondSignalStopsStuckCommand$")
	child.Env = append(os.Environ(), childEnv+"=1")
	child.Stderr = &stderr
	require.NoError(t, child.Start())
	done := make(chan error, 1)
	go func() { done <- child.Wait() }()
	defer func() { _ = child.Process.Kill() }()

	waitFor := func(text string) {
		require.Eventually(t, func() bool { return strings.Contains(stderr.String(), text) },
			5*time.Second, 10*time.Millisecond, "waiting for %q", text)
	}
	waitFor("started")
	require.NoError(t, child.Process.Signal(syscall.SIGTERM))
	waitFor("ignoring cancel")

	// The handler is released just after the cancel, so repeat the signal.
	deadline := time.After(3 * time.Second)
	for {
		_ = child.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-done:
			require.Error(t, err)
			return
		case <-deadline:
			t.Fatal("a second SIGTERM did not stop the command")
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func TestInitContractEndToEnd(t *testing.T) {
	t.Parallel()

	var dataReady atomic.Bool
	cfg := testServeConfig(&mockPlugin{name: "init-contract-plugin"}, "v1.0.0")
	cfg.PrepareServe = func(context.Context) error {
		if !dataReady.Load() {
			return fmt.Errorf("pricing cache not found: %w", ErrDataMissing)
		}
		return nil
	}
	cfg.Commands = map[Command]CommandFunc{CommandRefreshData: func(context.Context) error {
		dataReady.Store(true)
		return nil
	}}

	// 1. First serve launch fails with ExitDataMissing, empty stdout, message on stderr.
	var stdout, stderr bytes.Buffer
	launchCtx, cancelLaunch := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelLaunch()
	code := runCLI(launchCtx, cfg, []string{"serve"}, &stdout, &stderr, bytes.NewReader(nil))
	require.Equal(t, ExitDataMissing, code)
	assert.Empty(t, stdout.String())
	assert.Contains(t, stderr.String(), "pricing cache not found")
	assert.Contains(t, stderr.String(), errCodeDataMissing)

	// 2. Host runs refresh-data; it exits 0 without printing PORT=.
	stdout.Reset()
	stderr.Reset()
	code = runCLI(context.Background(), cfg, []string{"refresh-data"}, &stdout, &stderr, bytes.NewReader(nil))
	require.Equal(t, ax.ExitSuccess, code, "stderr=%s", stderr.String())
	assert.NotContains(t, stdout.String(), "PORT=")

	// 3. Next serve launch binds and announces PORT=<n>.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	cfg.Listener = ln

	var serveOut, serveErr syncBuffer
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan int, 1)
	go func() {
		done <- runCLI(ctx, cfg, []string{"--port", "0"}, &serveOut, &serveErr, bytes.NewReader(nil))
	}()

	require.Eventually(t, func() bool {
		return strings.HasPrefix(serveOut.String(), "PORT=")
	}, 3*time.Second, 10*time.Millisecond, "stderr=%s", serveErr.String())
	assert.Regexp(t, `^PORT=\d+\n$`, serveOut.String())

	cancel()
	select {
	case exitCode := <-done:
		assert.Equal(t, ax.ExitSuccess, exitCode, "stderr=%s", serveErr.String())
	case <-time.After(3 * time.Second):
		t.Fatal("serve did not exit after context cancel")
	}
}

func TestExitDataMissingDistinctFromAxCodes(t *testing.T) {
	t.Parallel()

	axCodes := []int{
		ax.ExitSuccess,
		ax.ExitInternal,
		ax.ExitValidation,
		ax.ExitNetwork,
		ax.ExitAuth,
	}
	assert.NotContains(t, axCodes, ExitDataMissing)
	assert.Equal(t, 10, ExitDataMissing, "hosts depend on this documented value")
}
