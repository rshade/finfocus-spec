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

//go:build unix

package testing_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const processGoneTimeout = 3 * time.Second

func pidFilePath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "plugin.pid")
}

// requireProcessGone fails unless the process recorded in pidFile has exited. An orphaned
// grandchild is reaped by its new parent, not the test, so the check polls briefly and also
// accepts a zombie.
func requireProcessGone(t *testing.T, pidFile string) {
	t.Helper()

	raw, err := os.ReadFile(pidFile)
	require.NoError(t, err, "plugin never wrote its pid file")
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	require.NoError(t, err)

	deadline := time.Now().Add(processGoneTimeout)
	for {
		if processExited(pid) {
			return
		}
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("plugin process %d still running after harness cleanup", pid)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// processExited reports whether pid is gone or a zombie. /proc exists only on Linux; elsewhere
// a zombie counts as running.
func processExited(pid int) bool {
	if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
		return true
	}
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	fields := bytes.Fields(raw[bytes.LastIndexByte(raw, ')')+1:])
	return len(fields) > 0 && string(fields[0]) == "Z"
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func TestBinaryHarnessStopsWrappedPlugin(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary compilation test in short mode")
	}

	binPath := buildMockPluginBinary(t)
	pidFile := pidFilePath(t)

	// The trailing ":" stops the shell from exec-ing the plugin, so the plugin runs as
	// a grandchild of the harness, as it would behind npx or a launcher script.
	script := shellQuote(binPath) + " --pid-file=" + shellQuote(pidFile) + "; :"
	harness := plugintesting.NewBinaryHarness(plugintesting.BinaryConfig{
		BinaryPath:      "/bin/sh",
		Args:            []string{"-c", script},
		StartupTimeout:  testBinaryStartupTimeout,
		ShutdownTimeout: testShortShutdownTimeout,
	})
	require.NoError(t, harness.Start(t.Context()))

	// The shell itself dies from SIGTERM, so Stop may report ErrUncleanShutdown; the
	// requirement under test is that no plugin process survives.
	_ = harness.Stop()
	requireProcessGone(t, pidFile)
}
