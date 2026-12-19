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

package ratecard_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/rshade/finfocus-spec/sdk/go/ratecard"
)

const schemaName = "rate_card.schema.json"

func compileSchema(t *testing.T) (*jsonschema.Schema, map[string]any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "schemas", schemaName))
	require.NoError(t, err)
	var document map[string]any
	require.NoError(t, json.Unmarshal(data, &document))
	compiler := jsonschema.NewCompiler()
	require.NoError(t, compiler.AddResource(schemaName, document))
	schema, err := compiler.Compile(schemaName)
	require.NoError(t, err)
	return schema, document
}

var plainNumber = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// asJSON converts a card to the values an editor checks: numbers stay numbers, and unquoted dates are strings.
func asJSON(t *testing.T, card []byte) any {
	t.Helper()
	var document yaml.Node
	require.NoError(t, yaml.Unmarshal(card, &document))
	return nodeValue(document.Content[0])
}

func nodeValue(node *yaml.Node) any {
	switch node.Kind {
	case yaml.MappingNode:
		values := map[string]any{}
		for i := 0; i < len(node.Content); i += 2 {
			values[node.Content[i].Value] = nodeValue(node.Content[i+1])
		}
		return values
	case yaml.SequenceNode:
		values := make([]any, len(node.Content))
		for i, child := range node.Content {
			values[i] = nodeValue(child)
		}
		return values
	case yaml.ScalarNode:
		if node.Style == 0 && plainNumber.MatchString(node.Value) {
			return json.Number(node.Value)
		}
		return node.Value
	case yaml.DocumentNode, yaml.AliasNode:
	}
	return nil
}

func TestSchemaAcceptsEveryCardThatLoads(t *testing.T) {
	schema, _ := compileSchema(t)
	for _, tc := range loadCases(t) {
		if tc.Error == nil {
			require.NoError(t, schema.Validate(asJSON(t, tc.text())), tc.Name)
		}
	}
}

func TestSchemaFieldsMatchTheParser(t *testing.T) {
	schema, document := compileSchema(t)
	fullCard := func() (map[string]any, map[string]any) {
		line := map[string]any{
			"sku": "gpu-a", "plan": "reserved", "unit": ratecard.UnitGPUHour, "rate": json.Number("1.00"),
			"region": "north-1", "effective_from": "2027-01-01", "effective_until": "2028-01-01",
		}
		return map[string]any{
			"version": json.Number("1"), "kind": ratecard.Kind, "name": "sample", "currency": "USD",
			"review_due": "2027-06-30", "rates": []any{line},
		}, line
	}
	check := func(card map[string]any, wantValid bool, message string) {
		t.Helper()
		data, err := json.Marshal(card)
		require.NoError(t, err)
		_, err = ratecard.Parse(data, sampleVocabulary())
		require.Equal(t, wantValid, err == nil, "parser, %s: %v", message, err)
		err = schema.Validate(card)
		require.Equal(t, wantValid, err == nil, "schema, %s: %v", message, err)
	}

	card, line := fullCard()
	check(card, true, "every field")
	requireSchemaFields(t, document, card)
	definitions, ok := document["$defs"].(map[string]any)
	require.True(t, ok)
	lineSchema, ok := definitions["rate_line"].(map[string]any)
	require.True(t, ok)
	requireSchemaFields(t, lineSchema, line)

	optional := []string{"region", "effective_from", "effective_until"}
	for field := range card {
		changed, _ := fullCard()
		delete(changed, field)
		check(changed, false, "without "+field)
	}
	for field := range line {
		changed, changedLine := fullCard()
		delete(changedLine, field)
		check(changed, slices.Contains(optional, field), "without "+field)
	}
	for _, inLine := range []bool{false, true} {
		changed, target := fullCard()
		if !inLine {
			target = changed
		}
		target["discount"] = "x"
		check(changed, false, "with an unknown field")
	}
	for field, value := range map[string]any{"version": json.Number("2"), "kind": "capacity"} {
		changed, _ := fullCard()
		changed[field] = value
		check(changed, false, "with another "+field)
	}
}

func requireSchemaFields(t *testing.T, object, example map[string]any) {
	t.Helper()
	properties, ok := object["properties"].(map[string]any)
	require.True(t, ok)
	require.ElementsMatch(t, slices.Collect(maps.Keys(properties)), slices.Collect(maps.Keys(example)))
}

func TestSchemaSuggestsTheStandardUnits(t *testing.T) {
	schema, _ := compileSchema(t)
	examples := schema.Properties["rates"].Items2020.Ref.Properties["unit"].Examples
	units := make([]any, 0, len(examples))
	for _, unit := range ratecard.StandardUnits() {
		units = append(units, unit)
	}
	require.Equal(t, units, examples)
}

func TestExampleCards(t *testing.T) {
	schema, _ := compileSchema(t)
	paths, err := filepath.Glob(filepath.Join("..", "..", "..", "examples", "rate-cards", "*.yaml"))
	require.NoError(t, err)
	require.Len(t, paths, 2)
	for _, path := range paths {
		data, readErr := os.ReadFile(path)
		require.NoError(t, readErr)
		require.NoError(t, schema.Validate(asJSON(t, data)), path)
		card, parseErr := ratecard.Parse(data, ratecard.Vocabulary{Units: ratecard.StandardUnits()})
		require.NoError(t, parseErr, path)
		for _, line := range card.Lines() {
			require.Equal(t, "1.00", line.Rate.String(), "%s: example rates must be obviously fake", path)
		}
	}
}
