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
	"io"
)

// RunCLIForTest runs the plugin CLI with the supplied args and writers.
// External tests use it so command behavior stays in package pluginsdk_test.
func RunCLIForTest(
	ctx context.Context,
	config ServeConfig,
	args []string,
	stdout, stderr io.Writer,
	stdin io.Reader,
) int {
	return runCLI(ctx, config, args, stdout, stderr, stdin)
}
