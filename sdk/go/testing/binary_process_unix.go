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

package testing

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const processGroupPollInterval = 10 * time.Millisecond

// configureProcess starts the plugin in its own process group and makes context
// cancellation kill the whole group, so processes a launcher started are not left behind.
func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = pluginProcAttr()
	cmd.Cancel = func() error {
		return killProcess(cmd)
	}
}

func killProcess(cmd *exec.Cmd) error {
	return signalProcessGroup(cmd, syscall.SIGKILL)
}

func terminateProcess(cmd *exec.Cmd) error {
	return signalProcessGroup(cmd, syscall.SIGTERM)
}

func signalProcessGroup(cmd *exec.Cmd, sig syscall.Signal) error {
	if err := syscall.Kill(-cmd.Process.Pid, sig); err != nil {
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	return nil
}

// awaitProcessGroupExit waits until every process in the plugin's group has exited. At
// the deadline it kills the group and reports true.
func awaitProcessGroupExit(cmd *exec.Cmd, deadline time.Time) bool {
	for {
		if !processGroupAlive(cmd.Process.Pid) {
			return false
		}
		if time.Now().After(deadline) {
			_ = killProcess(cmd)
			return true
		}
		time.Sleep(processGroupPollInterval)
	}
}
