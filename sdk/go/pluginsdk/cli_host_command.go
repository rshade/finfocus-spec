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

package pluginsdk

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/signal"
	"slices"
	"syscall"

	ax "github.com/rshade/ax-go"
	"github.com/spf13/cobra"
)

// Command names an optional command that a host can run on a plugin binary
// without starting the server. The value is both the subcommand name and the
// entry in the commands list that info prints. The set is closed, so that a
// host knows what each command means for every plugin.
type Command string

const (
	// CommandRefreshData downloads or refreshes local plugin data. The first
	// download is a refresh with nothing on disk yet. The function should keep
	// the previous data when it fails.
	CommandRefreshData Command = "refresh-data"
)

// CommandFunc runs one optional command. A nil error exits 0 unless ctx was
// cancelled. Any error exits non-zero, and an *ax.Error keeps its code, exit
// status, and hints. SIGINT and SIGTERM cancel ctx. Write progress to stderr.
type CommandFunc func(ctx context.Context) error

type hostCommandSpec struct {
	command Command
	short   string
	long    string
}

// hostCommandSpecs is the single source of truth for the optional commands.
// Adding a command requires a Command constant and an entry here.
//
//nolint:gochecknoglobals // Read-only table shared by validation, registration, and info.
var hostCommandSpecs = []hostCommandSpec{
	{
		command: CommandRefreshData,
		short:   "Download or refresh local plugin data",
		long:    "Download or refresh the plugin's local data without starting the gRPC server.",
	},
}

type hostCommandPreview struct {
	Action Command `json:"action"`
	Plugin string  `json:"plugin"`
}

func validateCommands(commands map[Command]CommandFunc) error {
	for _, command := range slices.Sorted(maps.Keys(commands)) {
		known := slices.ContainsFunc(hostCommandSpecs, func(spec hostCommandSpec) bool {
			return spec.command == command
		})
		if !known {
			return fmt.Errorf("ServeConfig.Commands has unknown command %q", string(command))
		}
		if commands[command] == nil {
			return fmt.Errorf("ServeConfig.Commands[%q] has a nil function", string(command))
		}
	}
	return nil
}

func supportedCommands(commands map[Command]CommandFunc) []Command {
	supported := make([]Command, 0, len(commands))
	for _, spec := range hostCommandSpecs {
		if commands[spec.command] != nil {
			supported = append(supported, spec.command)
		}
	}
	return supported
}

func addHostCommands(root *cobra.Command, config ServeConfig) {
	for _, spec := range hostCommandSpecs {
		if run := config.Commands[spec.command]; run != nil {
			root.AddCommand(newHostCommand(config, spec, run))
		}
	}
}

func newHostCommand(config ServeConfig, spec hostCommandSpec, run CommandFunc) *cobra.Command {
	return &cobra.Command{
		Use:   string(spec.command),
		Args:  cobra.NoArgs,
		Short: spec.short,
		Long: spec.long + " Progress is written to stderr. Interrupt and SIGTERM cancel it. " +
			"With --dry-run, print the planned action without running it.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if ax.DryRunFromContext(ctx) {
				return ax.WriteJSON(cmd.OutOrStdout(), ax.NewEnvelope(ctx, hostCommandPreview{
					Action: spec.command,
					Plugin: pluginCLIName(config),
				}))
			}
			return runHostCommand(ctx, run)
		},
	}
}

func runHostCommand(ctx context.Context, run CommandFunc) error {
	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Release the handler after the first signal, so that a second one ends a
	// function that ignores its context.
	defer context.AfterFunc(runCtx, stop)()
	err := run(runCtx)
	if err == nil {
		// A function may clean up and return nil after a cancel. The work was
		// still cut short, so the host must not read it as success.
		err = runCtx.Err()
	}
	if err != nil {
		return pluginError(ctx, err)
	}
	return nil
}

// pluginError keeps the code, exit status, and hints of an *ax.Error from plugin
// code. It copies the error, which the plugin owns, so that the message can
// include any text the plugin wrapped around it.
func pluginError(ctx context.Context, err error) *ax.Error {
	var axErr *ax.Error
	if errors.As(err, &axErr) && axErr != nil {
		structured := *axErr
		structured.Message = err.Error()
		return &structured
	}
	return ax.NewError(ctx, errCodeInternal, err.Error(),
		ax.WithErrorExitCode(ax.ExitInternal), ax.WithErrorCause(err))
}
