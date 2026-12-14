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
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"unicode/utf8"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

var (
	// ErrAllocatedServiceNameWithoutMethod indicates the FOCUS 1.5
	// allocated_service_name column is set without allocated_method_id.
	ErrAllocatedServiceNameWithoutMethod = errors.New(
		"allocated_service_name set requires allocated_method_id set",
	)

	// ErrRequesterDetailsMissing indicates principal_id or credential_id is set
	// without the FOCUS 1.5 requester_details column.
	ErrRequesterDetailsMissing = errors.New(
		"principal_id or credential_id set requires requester_details set",
	)

	// ErrInvalidRequesterDetails indicates the FOCUS 1.5 requester_details column is
	// set but does not match the FOCUS RequesterDetailsObject schema or disagrees with
	// principal_id and credential_id. Errors wrapping it never quote the value, which
	// can identify a person.
	ErrInvalidRequesterDetails = errors.New(
		"requester_details must be a FOCUS 1.5 RequesterDetailsObject array",
	)
)

// validateCostAndUsageColumnRules runs the FOCUS 1.4 column rules, then the FOCUS 1.5
// rules when any 1.5 column is set. In fail-fast mode it stops after the first error.
func validateCostAndUsageColumnRules(r *pbc.FocusCostRecord, opts ValidationOptions) []error {
	errs := validateFocus14Rules(r, opts)
	if len(errs) > 0 && opts.Mode == ValidationModeFailFast {
		return errs[:1]
	}
	if hasFocus15Columns(r) {
		errs = append(errs, validateFocus15Rules(r)...)
	}
	return errs
}

// hasFocus15Columns reports whether any FOCUS 1.5 Cost and Usage column is set. It is
// the one call-site guard, so records without these columns skip the 1.5 rules.
func hasFocus15Columns(r *pbc.FocusCostRecord) bool {
	return r.GetAllocatedServiceName() != "" || r.GetPrincipalId() != "" ||
		r.GetCredentialId() != "" || r.GetRequesterDetails() != ""
}

// validateFocus15Rules checks the FOCUS 1.5 Cost and Usage rules. It returns at most
// one error per column.
func validateFocus15Rules(r *pbc.FocusCostRecord) []error {
	var errs []error

	if r.GetAllocatedServiceName() != "" && r.GetAllocatedMethodId() == "" {
		errs = append(errs, NewValidationErrorWithCause(
			"allocated_service_name", "requires allocated_method_id",
			"", "allocated_method_id set",
			ErrAllocatedServiceNameWithoutMethod,
		))
	}

	principalID, credentialID := r.GetPrincipalId(), r.GetCredentialId()
	details := r.GetRequesterDetails()
	switch {
	case details == "" && (principalID != "" || credentialID != ""):
		errs = append(errs, NewValidationErrorWithCause(
			"requester_details", "required when principal_id or credential_id is set",
			"", "RequesterDetailsObject array",
			ErrRequesterDetailsMissing,
		))
	case details != "":
		if reason := requesterDetailsFailure(details, principalID != "", credentialID != ""); reason != "" {
			errs = append(errs, NewValidationErrorWithCause(
				"requester_details", reason,
				"", "RequesterDetailsObject array",
				ErrInvalidRequesterDetails,
			))
		}
	}

	return errs
}

// requesterDetailsFailure returns "" when details matches the FOCUS 1.5
// RequesterDetailsObject schema and agrees with the IDs, and otherwise the first
// failing rule (V3 to V10 in the data model) as a fixed reason. A reason names an
// entry by its 0-based index and never contains any part of the input.
func requesterDetailsFailure(details string, hasPrincipal, hasCredential bool) string {
	// encoding/json turns invalid UTF-8 in a string into U+FFFD instead of failing.
	if !utf8.ValidString(details) {
		return "must be valid UTF-8"
	}
	var entries []json.RawMessage
	if err := json.Unmarshal([]byte(details), &entries); err != nil || entries == nil {
		return "must be a JSON array"
	}
	if len(entries) == 0 {
		return "must hold at least one entry"
	}
	seen := make(map[string]struct{}, len(entries))
	for i, raw := range entries {
		key, value, reason := requesterEntry(raw)
		if reason == "" {
			reason = requesterKeyFailure(key, seen, hasPrincipal, hasCredential)
		}
		if reason == "" {
			reason = requesterValueFailure(value)
		}
		if reason != "" {
			return "entry " + strconv.Itoa(i) + ": " + reason
		}
		seen[key] = struct{}{}
	}
	return ""
}

// requesterEntry checks that raw is an object with exactly the members "key" and
// "value" and that "key" is a string, and returns the key and the raw value.
func requesterEntry(raw json.RawMessage) (string, json.RawMessage, string) {
	var entry map[string]json.RawMessage
	if err := json.Unmarshal(raw, &entry); err != nil || entry == nil {
		return "", nil, "must be a JSON object"
	}
	if hasRepeatedMember(raw, len(entry)) {
		return "", nil, "must not repeat a member name"
	}
	keyRaw, hasKey := entry["key"]
	value, hasValue := entry["value"]
	if !hasKey || !hasValue || len(entry) != 2 {
		return "", nil, `must have exactly the members "key" and "value"`
	}
	var key string
	if !isJSONString(keyRaw) || json.Unmarshal(keyRaw, &key) != nil {
		return "", nil, "key must be a string"
	}
	return key, value, ""
}

// requesterKeyFailure applies the key rules: allowed names, uniqueness, and the
// Principal and Credential entries' dependence on their IDs.
func requesterKeyFailure(key string, seen map[string]struct{}, hasPrincipal, hasCredential bool) string {
	switch {
	case key != "Principal" && key != "Credential" && !isFocusCustomName(key):
		return `key must be "Principal", "Credential", or match ^x_[A-Z][a-zA-Z0-9]*$`
	case hasKey(seen, key):
		return "key repeats an earlier entry"
	case key == "Principal" && !hasPrincipal:
		return "a Principal entry requires principal_id"
	case key == "Credential" && !hasCredential:
		return "a Credential entry requires credential_id"
	}
	return ""
}

// requesterValueFailure applies the value rules: a non-empty object whose Type, Name
// and Email are strings and whose other properties are non-null custom x_ names.
// Every property is checked before a reason is chosen, so the reason does not depend
// on map iteration order.
func requesterValueFailure(raw json.RawMessage) string {
	var value map[string]json.RawMessage
	if err := json.Unmarshal(raw, &value); err != nil || value == nil {
		return "value must be a JSON object"
	}
	if len(value) == 0 {
		return "value must have at least one property"
	}
	if hasRepeatedMember(raw, len(value)) {
		return "value must not repeat a property name"
	}
	var badStandard, unknownName, nullCustom bool
	for name, prop := range value {
		switch {
		case name == "Type" || name == "Name" || name == "Email":
			badStandard = badStandard || !isJSONString(prop)
		case !isFocusCustomName(name):
			unknownName = true
		case string(prop) == "null":
			nullCustom = true
		}
	}
	switch {
	case badStandard:
		return "value properties Type, Name and Email must be strings"
	case unknownName:
		return "value properties must be Type, Name, Email, or match ^x_[A-Z][a-zA-Z0-9]*$"
	case nullCustom:
		return "custom value properties must not be null"
	}
	return ""
}

// hasRepeatedMember reports whether the JSON object raw, which decoded to a map of
// members entries, names a member more than once. encoding/json keeps the last of
// repeated names while other parsers keep the first, so a value judged only by its
// decoded map could mean something else to the host that reads it.
func hasRepeatedMember(raw json.RawMessage, members int) bool {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		return false
	}
	count := 0
	for dec.More() {
		var skip json.RawMessage
		if _, err := dec.Token(); err != nil {
			return false
		}
		if err := dec.Decode(&skip); err != nil {
			return false
		}
		count++
	}
	return count != members
}

// isJSONString reports whether raw, a single JSON value, is a string.
func isJSONString(raw json.RawMessage) bool {
	return len(raw) > 0 && raw[0] == '"'
}

// isFocusCustomName reports whether s matches the FOCUS custom-name pattern
// ^x_[A-Z][a-zA-Z0-9]*$ without using regexp.
func isFocusCustomName(s string) bool {
	if len(s) < 3 || s[0] != 'x' || s[1] != '_' || s[2] < 'A' || s[2] > 'Z' {
		return false
	}
	for i := 3; i < len(s); i++ {
		c := s[i]
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

func hasKey(seen map[string]struct{}, key string) bool {
	_, ok := seen[key]
	return ok
}
