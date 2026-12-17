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
	"net/http"

	connect "connectrpc.com/connect/v2"
	"github.com/rs/zerolog"
)

// traceContextMiddleware leaves untraced HTTP requests untouched. Only RPCs need a fallback ID.
func traceContextMiddleware(next http.Handler) http.Handler {
	header := http.CanonicalHeaderKey(TraceIDMetadataKey)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id := r.Header.Get(header); id != "" {
			r = r.WithContext(ContextWithTraceID(r.Context(), validOrNewTraceID(id)))
		}
		next.ServeHTTP(w, r)
	})
}

// Observe failures before Connect serializes them, including those returned with HTTP 200.
func traceServerInterceptor(logger zerolog.Logger) connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			id := TraceIDFromContext(ctx)
			if id == "" {
				id = validOrNewTraceID("")
				ctx = ContextWithTraceID(ctx, id)
			}
			err := stampValidationTrace(next(ctx, spec, stream), id)
			if err != nil && id != "" {
				logger.WithLevel(handlerLogLevel(withGRPCStatus(err))).
					Str(FieldTraceID, id).
					Str(FieldOperation, spec.Procedure).
					Err(err).
					Msg("rpc failed")
			}
			return err
		}
	}
}
