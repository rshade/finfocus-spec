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

//nolint:testpackage // Benchmark the HTTP middleware without transport overhead.
package pluginsdk

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func BenchmarkTraceContextNoHeader(b *testing.B) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	handler := traceContextMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	b.ReportAllocs()
	for b.Loop() {
		handler.ServeHTTP(nil, req)
	}
}

func TestTraceContextNoHeaderAllocs(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	handler := traceContextMiddleware(http.HandlerFunc(func(_ http.ResponseWriter, got *http.Request) {
		if got != req {
			t.Fatal("absent trace replaced the request")
		}
	}))
	if allocs := testing.AllocsPerRun(200, func() { handler.ServeHTTP(nil, req) }); allocs != 0 {
		t.Fatalf("absent trace allocated %v times per request", allocs)
	}
}
