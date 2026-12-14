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

package finfocus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

type focus15Column struct {
	name   protoreflect.Name
	number protoreflect.FieldNumber
	value  string
}

func focus15Columns() []focus15Column {
	return []focus15Column{
		{"allocated_service_name", 69, "Compute"},
		{"principal_id", 70, "user-0001"},
		{"credential_id", 71, "key-0001"},
		{"requester_details", 72, `[{"key":"Principal","value":{"Type":"User"}}]`},
	}
}

func TestFocus15FieldNumbers(t *testing.T) {
	fields := (&pbc.FocusCostRecord{}).ProtoReflect().Descriptor().Fields()
	for _, column := range focus15Columns() {
		field := fields.ByName(column.name)
		require.NotNil(t, field, "%s is missing from FocusCostRecord", column.name)
		assert.Equal(t, column.number, field.Number(), column.name)
		assert.Equal(t, protoreflect.StringKind, field.Kind(), column.name)
		assert.Equal(t, protoreflect.Optional, field.Cardinality(), column.name)
		assert.False(t, field.HasPresence(), "%s must be a plain proto3 string", column.name)
	}
}

func TestFocus15ColumnsRoundTrip(t *testing.T) {
	record := &pbc.FocusCostRecord{}
	message := record.ProtoReflect()
	fields := message.Descriptor().Fields()
	for _, column := range focus15Columns() {
		field := fields.ByName(column.name)
		require.NotNil(t, field, "%s is missing from FocusCostRecord", column.name)
		message.Set(field, protoreflect.ValueOfString(column.value))
	}

	wire, err := proto.Marshal(record)
	require.NoError(t, err)
	decoded := &pbc.FocusCostRecord{}
	require.NoError(t, proto.Unmarshal(wire, decoded))
	assert.True(t, proto.Equal(record, decoded))
}
