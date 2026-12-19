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

package ratecard

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// field is one key of a mapping and its value. line is the key's line, which is the one that errors report.
type field struct {
	path  string
	line  int
	value *yaml.Node
}

func (f field) errorf(format string, args ...any) error {
	return &CardError{Path: f.path, Lines: []int{f.line}, Reason: fmt.Sprintf(format, args...)}
}

// hiddenCharacters are characters that most editors don't show. YAML libraries read the first three as line breaks, which
// can change quoted text and shift every later line number, and disagree on the last one, the byte order mark.
const hiddenCharacters = "\u0085\u2028\u2029" + byteOrderMark

const byteOrderMark = "\ufeff"

// decode returns the card's top-level node. It works on nodes because decoding into Go values would lose the text of a
// number and hide repeated keys.
func decode(data []byte) (*yaml.Node, error) {
	if len(data) > MaxCardBytes {
		return nil, &CardError{Reason: fmt.Sprintf("the card is larger than %d bytes", MaxCardBytes)}
	}
	if !utf8.Valid(data) {
		return nil, &CardError{Reason: "the card is not UTF-8 text"}
	}
	body := bytes.TrimPrefix(data, []byte(byteOrderMark))
	if at := bytes.IndexAny(body, hiddenCharacters); at >= 0 {
		return nil, &CardError{
			Lines:  []int{lineAfter(body[:at])},
			Reason: "the card contains a hidden character (U+0085, U+2028, U+2029 or U+FEFF); delete it",
		}
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document, extra yaml.Node
	if err := decoder.Decode(&document); errors.Is(err, io.EOF) {
		return nil, &CardError{Reason: "the card is empty"}
	} else if err != nil {
		return nil, invalidYAML(err)
	}
	if err := decoder.Decode(&extra); err == nil {
		return nil, &CardError{Reason: "the card has more than one YAML document"}
	} else if !errors.Is(err, io.EOF) {
		return nil, invalidYAML(err)
	}
	if err := refuseYAMLFeatures(&document); err != nil {
		return nil, err
	}
	return document.Content[0], nil
}

// lineAfter returns the number of the line that follows on from text. Lines can end in LF, CRLF or a lone CR.
func lineAfter(text []byte) int {
	return 1 + bytes.Count(text, []byte("\n")) + bytes.Count(text, []byte("\r")) - bytes.Count(text, []byte("\r\n"))
}

var yamlError = regexp.MustCompile(`(?s)^yaml: (?:line ([0-9]+): )?(.*)$`)

// invalidYAML reports the library's line only as a hint and leaves Lines empty, because the line is often one too low.
func invalidYAML(err error) error {
	reason, near := err.Error(), ""
	if match := yamlError.FindStringSubmatch(reason); match != nil {
		reason = match[2]
		if match[1] != "" {
			near = " near line " + match[1]
		}
	}
	return &CardError{Reason: "the card is not valid YAML" + near + ": " + reason}
}

// refuseYAMLFeatures rejects the YAML that lets a value come from somewhere else in the card or change its type. An alias
// always follows its anchor, so finding the anchor is enough.
func refuseYAMLFeatures(node *yaml.Node) error {
	feature := ""
	switch {
	case node.Anchor != "":
		feature = "an anchor (&) or alias (*)"
	case node.Style&yaml.TaggedStyle != 0:
		feature = "a tag (!)"
	}
	if feature != "" {
		return &CardError{Lines: []int{node.Line}, Reason: "a card cannot use " + feature + "; write the value out"}
	}
	for _, child := range node.Content {
		if err := refuseYAMLFeatures(child); err != nil {
			return err
		}
	}
	return nil
}

// readFields returns a mapping's fields by name. It refuses unknown, repeated and missing fields.
func readFields(node *yaml.Node, path string, required, optional []string) (map[string]field, error) {
	fields := make(map[string]field, len(required)+len(optional))
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i]
		name := key.Value
		found := field{path: joinPath(path, name), line: key.Line, value: node.Content[i+1]}
		if key.Kind != yaml.ScalarNode || (!slices.Contains(required, name) && !slices.Contains(optional, name)) {
			return nil, found.errorf("unknown field")
		}
		if first, repeated := fields[name]; repeated {
			return nil, found.errorf("repeated field; it is also on line %d", first.line)
		}
		fields[name] = found
	}
	for _, name := range required {
		if _, ok := fields[name]; !ok {
			return nil, field{path: joinPath(path, name), line: node.Line}.errorf("missing field")
		}
	}
	return fields, nil
}

func joinPath(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}
