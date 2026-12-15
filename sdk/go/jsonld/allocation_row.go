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

package jsonld

import (
	"sort"
	"strings"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// SerializeAllocationRow converts one allocation row to JSON-LD.
//
// cpuCost, memCost, and totalCost are Schema.org MonetaryAmount values when
// currency is set, and they are written even when zero. An idle row can cost
// nothing; omitting that zero would hide a reported figure. The subject map is
// the row's identity and is written in the clear, except that a personal-data
// pass does not apply to it. The kind entry is a contract discriminator
// (workload, __idle__, __cluster__). note and allocatedMethodDetails are free
// text and are hashed unless WithRawPersonalFields is set.
//
// @id hashes the sorted subject, currency, allocated method id, and allocated
// resource id. A subject key or value that contains a backslash, a newline, or
// '=' is escaped so it cannot collide with a different key. A component with
// none of those bytes is unchanged, so an ordinary subject keeps its document
// id. Costs, the note, and the method details are not part of the id, so a
// revised amount or a rewritten note keeps the same document id.
func (s *Serializer) SerializeAllocationRow(record *pbc.AllocationRow) ([]byte, error) {
	if record == nil {
		return nil, nilRecordError("provide a valid AllocationRow")
	}
	id, err := s.allocationDocumentID(record)
	if err != nil {
		return nil, err
	}
	doc := map[string]interface{}{
		jsonContextKey: s.context.Build(),
		JSONLDTypeKey:  AllocationRowType,
		JSONLDIDKey:    id,
	}
	if fieldsErr := s.serializeAllocationFields(doc, record); fieldsErr != nil {
		return nil, fieldsErr
	}
	return s.marshalDoc(doc)
}

func (s *Serializer) allocationDocumentID(record *pbc.AllocationRow) (string, error) {
	return s.documentID(
		allocationDocumentPrefix,
		"",
		canonicalStringMap(record.GetSubject()),
		record.GetCurrency(),
		record.GetAllocatedMethodId(),
		record.GetAllocatedResourceId(),
	)
}

func canonicalStringMap(values map[string]string) string {
	if len(values) == 0 {
		return ""
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b []byte
	for _, key := range keys {
		b = append(b, escapeSubjectComponent(key)...)
		b = append(b, '=')
		b = append(b, escapeSubjectComponent(values[key])...)
		b = append(b, '\n')
	}
	return string(b)
}

// escapeSubjectComponent leaves a string unchanged when it has no backslash,
// newline, or '='. Those three bytes are escaped so a value cannot spell another
// key=value line, and so a backslash cannot imitate the escape itself.
func escapeSubjectComponent(value string) string {
	if !strings.ContainsAny(value, "\\\n=") {
		return value
	}
	var b strings.Builder
	b.Grow(len(value) + 1)
	for i := range len(value) {
		switch value[i] {
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '=':
			b.WriteString(`\=`)
		default:
			b.WriteByte(value[i])
		}
	}
	return b.String()
}

func (s *Serializer) serializeAllocationFields(doc map[string]interface{}, record *pbc.AllocationRow) error {
	fw := s.newFieldWriter(doc)
	// Subject identifies the row. Values stay in the clear, including kind.
	if err := s.addMapField(doc, "subject", record.GetSubject()); err != nil {
		return err
	}
	currency := record.GetCurrency()
	fw.addReportedCost("cpuCost", record.GetCpuCost(), currency)
	fw.addReportedCost("memCost", record.GetMemCost(), currency)
	fw.addReportedCost("totalCost", record.GetTotalCost(), currency)
	fw.addString("currency", currency)
	fw.addPersonalString("note", record.GetNote())
	fw.addString("allocatedMethodId", record.GetAllocatedMethodId())
	fw.addPersonalString("allocatedMethodDetails", record.GetAllocatedMethodDetails())
	fw.addString("allocatedResourceId", record.GetAllocatedResourceId())
	return fw.Err()
}
