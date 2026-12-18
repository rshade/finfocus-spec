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

//go:build linux

package testing

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseProcStat(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		wantState byte
		wantPgrp  int
		wantOK    bool
	}{
		{name: "plain", raw: "42 (plugin) S 1 42 42 0 -1", wantState: 'S', wantPgrp: 42, wantOK: true},
		{name: "zombie", raw: "43 (plugin) Z 1 42 42 0 -1", wantState: 'Z', wantPgrp: 42, wantOK: true},
		{
			name:      "spaces and parens in name",
			raw:       "44 (my (odd) plugin) R 1 7 7 0",
			wantState: 'R',
			wantPgrp:  7,
			wantOK:    true,
		},
		{name: "no closing paren", raw: "45 (plugin S 1 7 7", wantOK: false},
		{name: "too few fields", raw: "46 (plugin) S 1", wantOK: false},
		{name: "non-numeric group", raw: "47 (plugin) S 1 x 7", wantOK: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state, pgrp, ok := parseProcStat([]byte(tc.raw))
			assert.Equal(t, tc.wantOK, ok)
			if tc.wantOK {
				assert.Equal(t, tc.wantState, state)
				assert.Equal(t, tc.wantPgrp, pgrp)
			}
		})
	}
}

// TestProcessGroupAliveIgnoresZombies leaves a child in its own group unreaped, so the
// group holds only a zombie: kill(-pgid, 0) still succeeds, but the group is not alive.
func TestProcessGroupAliveIgnoresZombies(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "true")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	require.NoError(t, cmd.Start())
	pid := cmd.Process.Pid
	t.Cleanup(func() { _ = cmd.Wait() })

	require.Eventually(t, func() bool {
		raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err != nil {
			return false
		}
		state, _, ok := parseProcStat(raw)
		return ok && state == 'Z'
	}, 5*time.Second, 5*time.Millisecond)

	require.NotErrorIs(t, syscall.Kill(-pid, 0), syscall.ESRCH, "the zombie still answers kill(-pgid, 0)")
	assert.False(t, processGroupAlive(pid))
	assert.True(t, processGroupAlive(syscall.Getpgrp()))
}
