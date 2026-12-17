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
	"fmt"
	"math"
	"strconv"
	"strings"

	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	carbonDocumentPrefix         = "urn:focus:carbon:"
	recommendationDocumentPrefix = "urn:focus:recommendation:"
	allocationDocumentPrefix     = "urn:focus:allocation:"

	quantitativeValueType = "schema:QuantitativeValue"
)

// WithRawPersonalFields writes free-form text and map values that can identify a
// person, or hold a secret, as they appear on the record. The default leaves them
// hashed: description, reasoning, allocation notes, allocation method details,
// termination reasons, resource tags, recommendation metadata, anomaly dimensions,
// and modify-action config values.
//
// The hash is "sha256:" plus the hex SHA-256 of the exact bytes, the same pseudonym
// as requester details. It is not anonymization. Anyone who holds a candidate value
// can hash it and match. Keys stay in the clear. Empty values are not hashed.
//
// Operational identifiers stay in the clear either way: record ids, account ids,
// resource ids and names, and allocation subject entries (the row's identity).
// FOCUS cost-record tags and requester details are unchanged; requester details
// still follow WithRawRequesterDetails.
func WithRawPersonalFields(include bool) SerializerOption {
	return func(s *Serializer) {
		s.options.IncludeRawPersonalFields = include
	}
}

func finiteFloat(name string, value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return &ValidationError{
			Field:      name,
			Message:    "value must be finite",
			Suggestion: "omit the field or supply a finite number",
		}
	}
	return nil
}

func hashParts(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(strconv.Itoa(len(p)))
		b.WriteByte(':')
		b.WriteString(p)
		b.WriteByte('|')
	}
	return requesterDetailsHash(b.String())[len("sha256:"):]
}

func (s *Serializer) documentID(prefix, explicit string, parts ...string) (string, error) {
	if explicit != "" {
		if err := s.validateUTF8("@id", explicit); err != nil {
			return "", err
		}
		return prefix + explicit, nil
	}
	for i, p := range parts {
		if err := s.validateUTF8(fmt.Sprintf("@id.part[%d]", i), p); err != nil {
			return "", err
		}
	}
	return prefix + hashParts(parts...), nil
}

func (s *Serializer) timestampString(ts *timestamppb.Timestamp) string {
	if ts == nil {
		return ""
	}
	return ts.AsTime().UTC().Format(s.options.DateFormat)
}

func (s *Serializer) enumString(value string) (string, bool) {
	if s.options.OmitEmptyFields && isUnspecifiedEnum(value) {
		return "", false
	}
	if s.options.UseIRIEnums {
		return "focus:" + toCamelCase(value), true
	}
	return value, true
}

func (fw *fieldWriter) addFiniteFloat(name string, value float64) {
	if fw.err != nil {
		return
	}
	if err := finiteFloat(name, value); err != nil {
		fw.err = err
		return
	}
	fw.s.addFloatField(fw.doc, name, value)
}

func (fw *fieldWriter) addPresentFloat(name string, present bool, value float64) {
	if fw.err != nil || !present {
		return
	}
	if err := finiteFloat(name, value); err != nil {
		fw.err = err
		return
	}
	fw.doc[name] = value
}

func (fw *fieldWriter) addFiniteCost(name string, value float64, currency string) {
	if fw.err != nil {
		return
	}
	if err := finiteFloat(name, value); err != nil {
		fw.err = err
		return
	}
	fw.s.addCostField(fw.doc, name, value, currency)
}

// addReportedCost writes a cost even when it is zero. Allocation rows use an
// explicit zero (an idle row can cost nothing) and that zero must survive OmitEmpty.
func (fw *fieldWriter) addReportedCost(name string, value float64, currency string) {
	if fw.err != nil {
		return
	}
	if err := finiteFloat(name, value); err != nil {
		fw.err = err
		return
	}
	if currency != "" {
		fw.doc[name] = map[string]interface{}{
			JSONLDTypeKey: "schema:MonetaryAmount",
			jsonValueKey:  value,
			"currency":    currency,
		}
		return
	}
	fw.doc[name] = value
}

func (fw *fieldWriter) addQuantitative(name string, present bool, value float64, unit string) {
	if fw.err != nil || !present {
		return
	}
	if err := finiteFloat(name, value); err != nil {
		fw.err = err
		return
	}
	if err := fw.s.validateUTF8(name+".unit", unit); err != nil {
		fw.err = err
		return
	}
	q := map[string]interface{}{
		JSONLDTypeKey: quantitativeValueType,
		jsonValueKey:  value,
	}
	if unit != "" || !fw.s.options.OmitEmptyFields {
		q["unitText"] = unit
	}
	fw.doc[name] = q
}

func (fw *fieldWriter) addPersonalString(name, value string) {
	if fw.err != nil {
		return
	}
	if err := fw.s.validateUTF8(name, value); err != nil {
		fw.err = err
		return
	}
	stored := value
	if value != "" && !fw.s.options.IncludeRawPersonalFields {
		stored = requesterDetailsHash(value)
	}
	if err := fw.s.addStringField(fw.doc, name, stored); err != nil {
		fw.err = err
	}
}

func (fw *fieldWriter) addPersonalMap(name string, values map[string]string) {
	if fw.err != nil {
		return
	}
	if fw.s.options.OmitEmptyFields && len(values) == 0 {
		return
	}
	if values == nil {
		return
	}
	out := make(map[string]interface{}, len(values))
	for key, value := range values {
		if err := fw.s.validateUTF8(name+".<key>", key); err != nil {
			fw.err = err
			return
		}
		if err := fw.s.validateUTF8(name+"."+key, value); err != nil {
			fw.err = err
			return
		}
		if value == "" || fw.s.options.IncludeRawPersonalFields {
			out[key] = value
			continue
		}
		out[key] = requesterDetailsHash(value)
	}
	fw.doc[name] = out
}

func (s *Serializer) personalStringList(field string, values []string) ([]string, error) {
	if len(values) == 0 {
		return nil, nil
	}
	out := make([]string, len(values))
	for i, value := range values {
		name := fmt.Sprintf("%s[%d]", field, i)
		if err := s.validateUTF8(name, value); err != nil {
			return nil, err
		}
		if value == "" || s.options.IncludeRawPersonalFields {
			out[i] = value
			continue
		}
		out[i] = requesterDetailsHash(value)
	}
	return out, nil
}
