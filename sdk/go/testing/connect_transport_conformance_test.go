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

package testing_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestRunConnectTransportConformance_Mock(t *testing.T) {
	plugintesting.RunConnectTransportConformance(t, plugintesting.NewMockPlugin())
}

func TestDoneLocalContextFailsWhenStatusesMatch(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		newCtx func() (context.Context, context.CancelFunc)
		call   func(context.Context) error
	}{
		{
			name:   "cancelled",
			newCtx: alreadyCanceledContext,
			call: func(context.Context) error {
				return status.Error(codes.Canceled, "cancelled")
			},
		},
		{
			name:   "expired",
			newCtx: alreadyExpiredContext,
			call: func(context.Context) error {
				return status.Error(codes.DeadlineExceeded, "expired")
			},
		},
		{
			name:   "cancelled calls return OK",
			newCtx: alreadyCanceledContext,
			call:   func(context.Context) error { return nil },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := plugintesting.CompareTransportCallsForTest(tt.newCtx, "Name", tt.call, tt.call)
			if err == nil {
				t.Fatal("matching statuses passed on a done local context")
			}
			if !strings.Contains(err.Error(), "local context") {
				t.Fatalf("error %v", err)
			}
		})
	}
}

func TestCompareTransportCallsReadsContextBeforeCancel(t *testing.T) {
	t.Parallel()
	var firstDone <-chan struct{}
	err := plugintesting.CompareTransportCallsForTest(liveCallContext, "Name",
		func(ctx context.Context) error {
			if ctx.Err() != nil {
				t.Fatalf("context: %v", ctx.Err())
			}
			firstDone = ctx.Done()
			return nil
		},
		func(ctx context.Context) error {
			if ctx.Done() == firstDone {
				t.Fatal("gRPC and Connect shared a context")
			}
			select {
			case <-firstDone:
			default:
				t.Fatal("grpc context is still live during the connect call")
			}
			if ctx.Err() != nil {
				t.Fatalf("connect context: %v", ctx.Err())
			}
			if _, ok := ctx.Deadline(); !ok {
				t.Fatal("connect call has no deadline")
			}
			return nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestExpiredCallDoesNotExpireTheOtherTransport(t *testing.T) {
	t.Parallel()
	var calls int
	newCtx := func() (context.Context, context.CancelFunc) {
		calls++
		if calls == 1 {
			return alreadyExpiredContext()
		}
		return liveCallContext()
	}
	var secondErr error
	err := plugintesting.CompareTransportCallsForTest(newCtx, "GetCarbonEmissions",
		func(ctx context.Context) error {
			return status.Error(codes.DeadlineExceeded, ctx.Err().Error())
		},
		func(ctx context.Context) error {
			secondErr = ctx.Err()
			return status.Error(codes.DeadlineExceeded, "plugin")
		},
	)
	if err == nil {
		t.Fatal("expired local context passed with matching statuses")
	}
	if !strings.Contains(err.Error(), "local context") {
		t.Fatalf("error %v", err)
	}
	if secondErr != nil {
		t.Fatalf("connect context: %v", secondErr)
	}
}

func TestLiveContextKeepsMatchingPluginStatus(t *testing.T) {
	t.Parallel()
	call := func(ctx context.Context) error {
		if ctx.Err() != nil {
			t.Fatalf("context: %v", ctx.Err())
		}
		return status.Error(codes.Canceled, "plugin")
	}
	err := plugintesting.CompareTransportCallsForTest(liveCallContext, "DismissRecommendation", call, call)
	if err != nil {
		t.Fatal(err)
	}
}

func liveCallContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), time.Minute)
}

func alreadyCanceledContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func alreadyExpiredContext() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
}
