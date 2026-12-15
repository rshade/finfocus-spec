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
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
)

func TestRecordIteratorYieldsOnePageInOrder(t *testing.T) {
	fetches := 0
	it := pluginsdk.NewRecordIterator(
		context.Background(), "", func(_ context.Context, token string) ([]string, string, error) {
			fetches++
			assert.Empty(t, token)
			return []string{"a", "b", "c"}, "", nil
		},
	)
	var got []string
	for it.Next() {
		got = append(got, it.Record())
	}
	require.NoError(t, it.Err())
	assert.Equal(t, []string{"a", "b", "c"}, got)
	assert.Equal(t, 1, fetches)
	assert.Empty(t, it.Record())
}

func TestRecordIteratorFollowsOpaqueTokens(t *testing.T) {
	var seen []string
	step := 0
	it := pluginsdk.NewRecordIterator(
		context.Background(), "resume", func(_ context.Context, token string) ([]string, string, error) {
			seen = append(seen, token)
			step++
			if step == 1 {
				return []string{"a"}, "%%not-a-number%%", nil
			}
			return []string{"b"}, "", nil
		},
	)
	var got []string
	for it.Next() {
		got = append(got, it.Record())
	}
	require.NoError(t, it.Err())
	assert.Equal(t, []string{"a", "b"}, got)
	assert.Equal(t, []string{"resume", "%%not-a-number%%"}, seen)
}

func TestRecordIteratorStopsOnRepeatedToken(t *testing.T) {
	calls := 0
	it := pluginsdk.NewRecordIterator(
		context.Background(),
		"",
		func(context.Context, string) ([]string, string, error) {
			calls++
			if calls == 1 {
				return []string{"a"}, "tok", nil
			}
			return []string{"b"}, "tok", nil
		},
	)
	require.True(t, it.Next())
	assert.Equal(t, "a", it.Record())
	require.False(t, it.Next())
	require.ErrorIs(t, it.Err(), pluginsdk.ErrRepeatedPageToken)
	assert.Equal(t, 2, calls)
}

func TestRecordIteratorStopsAfterEmptyTokenedPages(t *testing.T) {
	calls := 0
	it := pluginsdk.NewRecordIterator(
		context.Background(),
		"",
		func(context.Context, string) ([]string, string, error) {
			calls++
			return nil, fmt.Sprintf("t%d", calls), nil
		},
	)
	require.False(t, it.Next())
	require.Error(t, it.Err())
	require.ErrorContains(t, it.Err(), "pagination safety: exceeded 10 consecutive empty pages")
	assert.Equal(t, 10, calls)
}

func TestRecordIteratorSkipsEmptyPagesThenYields(t *testing.T) {
	calls := 0
	it := pluginsdk.NewRecordIterator(
		context.Background(),
		"",
		func(context.Context, string) ([]string, string, error) {
			calls++
			if calls < 10 {
				return nil, fmt.Sprintf("t%d", calls), nil
			}
			return []string{"z"}, "", nil
		},
	)
	require.True(t, it.Next())
	assert.Equal(t, "z", it.Record())
	require.False(t, it.Next())
	require.NoError(t, it.Err())
	assert.Equal(t, 10, calls)
}

func TestRecordIteratorKeepsFetchError(t *testing.T) {
	sentinel := errors.New("page failed")
	calls := 0
	it := pluginsdk.NewRecordIterator(
		context.Background(),
		"",
		func(context.Context, string) ([]string, string, error) {
			calls++
			if calls == 1 {
				return []string{"a"}, "next", nil
			}
			return []string{"b"}, "later", sentinel
		},
	)
	require.True(t, it.Next())
	assert.Equal(t, "a", it.Record())
	require.False(t, it.Next())
	assert.ErrorIs(t, it.Err(), sentinel)
}

func TestRecordIteratorCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	it := pluginsdk.NewRecordIterator(ctx, "", func(context.Context, string) ([]string, string, error) {
		t.Fatal("fetch should not run")
		return nil, "", nil
	})
	require.False(t, it.Next())
	assert.ErrorIs(t, it.Err(), context.Canceled)
}

func TestRecordIteratorNilFetchAndNilIterator(t *testing.T) {
	it := pluginsdk.NewRecordIterator[string](context.Background(), "", nil)
	require.False(t, it.Next())
	require.ErrorContains(t, it.Err(), "no fetch function")

	var none *pluginsdk.RecordIterator[string]
	require.False(t, none.Next())
	require.ErrorContains(t, none.Err(), "iterator is nil")
	assert.Empty(t, none.Record())
}

func TestRecordIteratorNilContext(t *testing.T) {
	// The constructor rejects a nil context. SA1012 otherwise forbids passing one.
	var ctx context.Context
	it := pluginsdk.NewRecordIterator[string](ctx, "", func(context.Context, string) ([]string, string, error) {
		return []string{"a"}, "", nil
	})
	require.False(t, it.Next())
	assert.ErrorContains(t, it.Err(), "context is nil")
}
