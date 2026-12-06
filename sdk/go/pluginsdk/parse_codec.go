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
	"fmt"
	"io"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/connect/v2/connectproto"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/mem"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
)

const (
	parseFilesFieldNumber    protowire.Number = 2
	parseRootPathFieldNumber protowire.Number = 3
)

// conflictingParseInput scans only top-level tags. The stock decoder remains
// authoritative for malformed data and repeated occurrences of the same arm.
func conflictingParseInput(data []byte) bool {
	var files, root bool
	for len(data) > 0 {
		number, kind, n := protowire.ConsumeTag(data)
		if n < 0 {
			return false
		}
		data = data[n:]
		size := protowire.ConsumeFieldValue(number, kind, data)
		if size < 0 {
			return false
		}
		if kind == protowire.BytesType {
			files = files || number == parseFilesFieldNumber
			root = root || number == parseRootPathFieldNumber
		}
		data = data[size:]
	}
	return files && root
}

type parseGRPCCodec struct{ encoding.CodecV2 }

// Unmarshal delegates stock decoding and preserves input conflict evidence.
func (c *parseGRPCCodec) Unmarshal(data mem.BufferSlice, message any) error {
	if err := c.CodecV2.Unmarshal(data, message); err != nil {
		return err
	}
	if req, isParse := message.(*pbc.ParseRequest); isParse && conflictingParseInput(data.Materialize()) {
		req.Input = nil
	}
	return nil
}

type parseConnectCodec struct{}

// Name selects the protobuf codec for this parsing handler.
func (*parseConnectCodec) Name() string { return "proto" }

// MarshalWrite writes ordinary protobuf response encoding to dst.
func (*parseConnectCodec) MarshalWrite(_ context.Context, dst io.Writer, message any) error {
	m, ok := message.(proto.Message)
	if !ok {
		return fmt.Errorf("cannot marshal %T as protobuf", message)
	}
	data, err := proto.Marshal(m)
	if err != nil {
		return err
	}
	_, err = dst.Write(data)
	return err
}

// UnmarshalRead rejects conflicting parsing inputs through typed validation.
func (*parseConnectCodec) UnmarshalRead(_ context.Context, src io.Reader, message any) error {
	m, ok := message.(proto.Message)
	if !ok {
		return fmt.Errorf("cannot unmarshal %T as protobuf", message)
	}
	data, err := io.ReadAll(src)
	if err != nil {
		return err
	}
	if err = proto.Unmarshal(data, m); err != nil {
		return err
	}
	if req, isParse := message.(*pbc.ParseRequest); isParse && conflictingParseInput(data) {
		req.Input = nil
	}
	return nil
}

// parseProcedureOptions swaps the parse codec in for the Parse procedure only, matching the
// per-handler codec the Connect handler used before the v2 migration. Every other procedure keeps
// the default protobuf and JSON codecs.
func parseProcedureOptions() connecthttp.Option {
	parseOpts := []connecthttp.Option{
		connecthttp.WithCodecs(&parseConnectCodec{}, connectproto.NewJSONCodec()),
	}
	return connecthttp.WithConditionalOptions(func(spec connect.Spec) []connecthttp.Option {
		if spec.Procedure == pbcconnect.CostParseServiceParseProcedure {
			return parseOpts
		}
		return nil
	})
}
