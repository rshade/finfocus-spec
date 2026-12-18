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
	"bytes"
	"errors"
	"os"
	"strconv"
	"syscall"
)

// pluginProcAttr also sets Pdeathsig: the plugin leaves the terminal's foreground group,
// so Ctrl-C no longer reaches it, and the kernel kills it if the test process dies first.
// Pdeathsig follows the OS thread that started the child; the Go runtime only ends such
// a thread when a goroutine exits while locked to it, which test code rarely does.
func pluginProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
}

// processGroupAlive reports whether any process in group pgid is still running. A zombie
// does not count: a plugin orphaned under a PID 1 that never reaps (a container started
// without an init) would otherwise look alive until ShutdownTimeout.
func processGroupAlive(pgid int) bool {
	if errors.Is(syscall.Kill(-pgid, 0), syscall.ESRCH) {
		return false
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return true
	}
	for _, entry := range entries {
		if _, convErr := strconv.Atoi(entry.Name()); convErr != nil {
			continue
		}
		raw, readErr := os.ReadFile("/proc/" + entry.Name() + "/stat")
		if readErr != nil {
			continue
		}
		if state, group, ok := parseProcStat(raw); ok && group == pgid && state != 'Z' {
			return true
		}
	}
	return false
}

// parseProcStat reads the state and process group from a /proc/<pid>/stat line. The command
// name in parentheses may contain spaces and parentheses, so fields are read after the last ')'.
func parseProcStat(raw []byte) (byte, int, bool) {
	end := bytes.LastIndexByte(raw, ')')
	if end < 0 {
		return 0, 0, false
	}
	fields := bytes.Fields(raw[end+1:])
	const stateField, pgrpField = 0, 2
	if len(fields) <= pgrpField || len(fields[stateField]) != 1 {
		return 0, 0, false
	}
	pgrp, err := strconv.Atoi(string(fields[pgrpField]))
	if err != nil {
		return 0, 0, false
	}
	return fields[stateField][0], pgrp, true
}
