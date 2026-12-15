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

package pluginsdk_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
)

func BenchmarkRecordIteratorOnePage(b *testing.B) {
	items := make([]string, 32)
	for i := range items {
		items[i] = "item"
	}
	fetch := func(context.Context, string) ([]string, string, error) {
		return items, "", nil
	}
	b.ReportAllocs()
	for b.Loop() {
		it := pluginsdk.NewRecordIterator(context.Background(), "", fetch)
		for it.Next() {
			_ = it.Record()
		}
		if err := it.Err(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRecordIteratorOpaqueTokens(b *testing.B) {
	const pages = 20
	tokens := make([]string, pages)
	for i := range tokens {
		tokens[i] = "opaque-" + strconv.Itoa(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		page := 0
		it := pluginsdk.NewRecordIterator(
			context.Background(), "", func(context.Context, string) ([]string, string, error) {
				page++
				if page == pages {
					return []string{"last"}, "", nil
				}
				return []string{"row"}, tokens[page], nil
			},
		)
		for it.Next() {
			_ = it.Record()
		}
		if err := it.Err(); err != nil {
			b.Fatal(err)
		}
	}
}
