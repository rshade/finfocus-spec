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
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// SerializeCarbonEmission converts one provider monthly inventory row to JSON-LD.
//
// The document is a focus:CarbonEmissionRecord. emissions is a Schema.org
// QuantitativeValue when value is set, including an explicit zero. A nil value
// is omitted: this serializer does not invent a zero. The @id is urn:focus:carbon:
// plus the record id. An empty id hashes the stable identity (provider, source,
// account, region, service, period, method, scope) and leaves model_version,
// the measured value, and retrieved_at out, matching the proto identity rule.
//
// The document has no cost, resource, or billing-row link. Callers must not
// attribute the row to a cost record or combine rows across methods or scopes.
// This method serializes one row; it does not merge rows.
func (s *Serializer) SerializeCarbonEmission(record *pbc.CarbonEmissionRecord) ([]byte, error) {
	if record == nil {
		return nil, nilRecordError("provide a valid CarbonEmissionRecord")
	}
	id, err := s.carbonDocumentID(record)
	if err != nil {
		return nil, err
	}
	doc := map[string]interface{}{
		jsonContextKey: s.context.Build(),
		JSONLDTypeKey:  CarbonEmissionRecordType,
		JSONLDIDKey:    id,
	}
	if fieldsErr := s.serializeCarbonFields(doc, record); fieldsErr != nil {
		return nil, fieldsErr
	}
	return s.marshalDoc(doc)
}

func (s *Serializer) carbonDocumentID(record *pbc.CarbonEmissionRecord) (string, error) {
	return s.documentID(
		carbonDocumentPrefix,
		record.GetId(),
		record.GetProvider(),
		record.GetSource(),
		record.GetAccountId(),
		record.GetRegion(),
		record.GetService(),
		s.timestampString(record.GetStart()),
		s.timestampString(record.GetEnd()),
		record.GetMethod().String(),
		record.GetScope().String(),
	)
}

func (s *Serializer) serializeCarbonFields(doc map[string]interface{}, record *pbc.CarbonEmissionRecord) error {
	fw := s.newFieldWriter(doc)
	fw.addString("provider", record.GetProvider())
	fw.addString("source", record.GetSource())
	fw.addString("accountId", record.GetAccountId())
	fw.addString("region", record.GetRegion())
	fw.addString("service", record.GetService())
	fw.addTimestamp("start", record.GetStart())
	fw.addTimestamp("end", record.GetEnd())
	fw.addEnum("method", record.GetMethod().String())
	fw.addEnum("scope", record.GetScope().String())
	fw.addString("modelVersion", record.GetModelVersion())
	fw.addQuantitative("emissions", record.Value != nil, record.GetValue(), record.GetUnit())
	fw.addTimestamp("retrievedAt", record.GetRetrievedAt())
	return fw.Err()
}
