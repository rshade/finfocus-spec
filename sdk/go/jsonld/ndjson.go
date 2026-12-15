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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// ValidateOutputNDJSON checks an NDJSON buffer when a write failed mid-stream.
// Each non-empty line must be one JSON value. Unlike ValidateOutputJSON, the
// buffer is not one JSON document. A clean cancel between records does not set
// CorruptedOnCancel: the bytes already written are whole lines.
func (r *StreamResult) ValidateOutputNDJSON(data []byte) error {
	if r == nil || !r.CorruptedOnCancel {
		return nil
	}
	if len(data) == 0 {
		return nil
	}
	lines := bytes.Split(data, []byte("\n"))
	if len(lines) > 0 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	for i, line := range lines {
		if len(line) == 0 || !json.Valid(line) {
			return fmt.Errorf("%w: line %d", ErrOutputCorrupted, i)
		}
	}
	return nil
}

// StreamCarbonEmissionNDJSON writes one compact JSON-LD document per line.
// PrettyPrint is ignored so each line stays a single JSON value.
// A nil channel yields an empty result. StreamLimits apply. A record that fails
// serialization or exceeds MaxRecordSize is recorded on StreamResult and skipped.
// A writer error stops the stream and sets CorruptedOnCancel.
func (s *Serializer) StreamCarbonEmissionNDJSON(
	ctx context.Context,
	records <-chan *pbc.CarbonEmissionRecord,
	w io.Writer,
) (*StreamResult, error) {
	return writeNDJSON(ctx, s, records, (*Serializer).SerializeCarbonEmission, w)
}

// WriteCarbonEmissionNDJSON writes records as NDJSON. A nil or empty slice
// writes nothing.
func (s *Serializer) WriteCarbonEmissionNDJSON(
	ctx context.Context,
	records []*pbc.CarbonEmissionRecord,
	w io.Writer,
) (*StreamResult, error) {
	return writeNDJSONSlice(ctx, s, records, (*Serializer).SerializeCarbonEmission, w)
}

// StreamRecommendationNDJSON writes one compact recommendation document per line.
// See StreamCarbonEmissionNDJSON for limits, errors, and cancellation.
func (s *Serializer) StreamRecommendationNDJSON(
	ctx context.Context,
	records <-chan *pbc.Recommendation,
	w io.Writer,
) (*StreamResult, error) {
	return writeNDJSON(ctx, s, records, (*Serializer).SerializeRecommendation, w)
}

// WriteRecommendationNDJSON writes recommendations as NDJSON.
func (s *Serializer) WriteRecommendationNDJSON(
	ctx context.Context,
	records []*pbc.Recommendation,
	w io.Writer,
) (*StreamResult, error) {
	return writeNDJSONSlice(ctx, s, records, (*Serializer).SerializeRecommendation, w)
}

// StreamAllocationRowNDJSON writes one compact allocation document per line.
// See StreamCarbonEmissionNDJSON for limits, errors, and cancellation.
func (s *Serializer) StreamAllocationRowNDJSON(
	ctx context.Context,
	records <-chan *pbc.AllocationRow,
	w io.Writer,
) (*StreamResult, error) {
	return writeNDJSON(ctx, s, records, (*Serializer).SerializeAllocationRow, w)
}

// WriteAllocationRowNDJSON writes allocation rows as NDJSON.
func (s *Serializer) WriteAllocationRowNDJSON(
	ctx context.Context,
	records []*pbc.AllocationRow,
	w io.Writer,
) (*StreamResult, error) {
	return writeNDJSONSlice(ctx, s, records, (*Serializer).SerializeAllocationRow, w)
}

func writeNDJSONSlice[T any](
	ctx context.Context,
	s *Serializer,
	records []T,
	serialize func(*Serializer, T) ([]byte, error),
	w io.Writer,
) (*StreamResult, error) {
	ch := make(chan T, len(records))
	for _, record := range records {
		ch <- record
	}
	close(ch)
	return writeNDJSON(ctx, s, ch, serialize, w)
}

func writeNDJSON[T any](
	ctx context.Context,
	s *Serializer,
	records <-chan T,
	serialize func(*Serializer, T) ([]byte, error),
	w io.Writer,
) (*StreamResult, error) {
	result := &StreamResult{Errors: make([]*StreamError, 0)}
	if records == nil {
		return result, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	limits := s.options.StreamLimits
	index := 0
	for {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		case record, ok := <-records:
			if !ok {
				return result, nil
			}
			if limits.MaxRecords > 0 && result.RecordsWritten >= limits.MaxRecords {
				return result, ErrMaxRecordsExceeded
			}
			if err := writeNDJSONRecord(s, w, result, index, limits.MaxRecordSize, record, serialize); err != nil {
				return result, err
			}
			index++
		}
	}
}

func writeNDJSONRecord[T any](
	s *Serializer,
	w io.Writer,
	result *StreamResult,
	index int,
	maxRecordSize int,
	record T,
	serialize func(*Serializer, T) ([]byte, error),
) error {
	// One JSON value per line. PrettyPrint stays on for Serialize* and is
	// compacted here so a shared serializer cannot break NDJSON.
	encoded, skip := encodeNDJSONRecord(s, result, index, maxRecordSize, record, serialize)
	if skip {
		return nil
	}
	if writeErr := writeNDJSONLine(w, encoded); writeErr != nil {
		result.CorruptedOnCancel = true
		appendStreamError(result, index, "write failed", writeErr)
		return fmt.Errorf("failed to write NDJSON record: %w", writeErr)
	}
	result.RecordsWritten++
	return nil
}

func encodeNDJSONRecord[T any](
	s *Serializer,
	result *StreamResult,
	index int,
	maxRecordSize int,
	record T,
	serialize func(*Serializer, T) ([]byte, error),
) ([]byte, bool) {
	data, err := serialize(s, record)
	if err != nil {
		appendStreamError(result, index, streamErrSerializationFailed, err)
		return nil, true
	}
	encoded, compactErr := compactJSON(data)
	if compactErr != nil {
		appendStreamError(result, index, streamErrSerializationFailed, compactErr)
		return nil, true
	}
	if maxRecordSize > 0 && len(encoded) > maxRecordSize {
		appendStreamError(result, index,
			fmt.Sprintf("record size %d exceeds limit %d", len(encoded), maxRecordSize),
			ErrRecordTooLarge)
		return nil, true
	}
	return encoded, false
}

func appendStreamError(result *StreamResult, index int, message string, err error) {
	result.Errors = append(result.Errors, &StreamError{
		Index:   index,
		Message: message,
		Err:     err,
	})
}

func compactJSON(data []byte) ([]byte, error) {
	var compact bytes.Buffer
	if err := json.Compact(&compact, data); err != nil {
		return nil, err
	}
	return compact.Bytes(), nil
}

func writeNDJSONLine(w io.Writer, data []byte) error {
	line := make([]byte, len(data)+1)
	copy(line, data)
	line[len(data)] = '\n'
	_, err := w.Write(line)
	return err
}
