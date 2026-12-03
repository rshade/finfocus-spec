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
	"sync"
	"sync/atomic"

	"github.com/rs/zerolog/log"
)

// maxUnknownValuesTracked caps each warner's dedup set, so a peer sending many
// distinct unknown values cannot grow process memory without limit.
const maxUnknownValuesTracked = 64

// unknownValueWarner logs an enum value this SDK does not define the first time it
// is seen, so a reader called on every request produces one warning per value.
// Once maxUnknownValuesTracked values are recorded, new values are no longer
// recorded or logged. The zero value is not usable; set field and the messages.
type unknownValueWarner struct {
	field      string
	unknownMsg string
	limitMsg   string

	seen    sync.Map
	tracked atomic.Int32
}

// warn logs raw unless it was already logged or the cap is reached. Concurrent
// first sightings can overshoot the cap by at most the number of racing goroutines.
func (w *unknownValueWarner) warn(raw int32) {
	if w.tracked.Load() >= maxUnknownValuesTracked {
		return
	}
	if _, seen := w.seen.LoadOrStore(raw, struct{}{}); seen {
		return
	}
	log.Warn().Int32(w.field, raw).Msg(w.unknownMsg)
	if w.tracked.Add(1) == maxUnknownValuesTracked {
		log.Warn().Int("limit", maxUnknownValuesTracked).Msg(w.limitMsg)
	}
}

// reset forgets every recorded value. Tests use it to start from a clean state.
func (w *unknownValueWarner) reset() {
	w.seen.Clear()
	w.tracked.Store(0)
}
