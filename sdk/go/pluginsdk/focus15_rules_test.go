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

package pluginsdk_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func TestValidateFocusRecord_AllocatedServiceName(t *testing.T) {
	tests := []struct {
		name        string
		methodID    string
		serviceName string
		wantErr     bool
	}{
		{name: "service name with method", methodID: "proportional-cpu", serviceName: "Compute"},
		{name: "method without service name (FOCUS 1.3 record)", methodID: "proportional-cpu"},
		{name: "neither set"},
		{name: "service name without method", serviceName: "Compute", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := createValidFocusRecord()
			record.AllocatedMethodId = tt.methodID
			if tt.methodID != "" {
				record.AllocatedResourceId = "pod-1"
			}
			record.AllocatedServiceName = tt.serviceName

			err := pluginsdk.ValidateFocusRecord(record)
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("ValidateFocusRecord: %v", err)
				}
				return
			}
			if !errors.Is(err, pluginsdk.ErrAllocatedServiceNameWithoutMethod) {
				t.Fatalf("error = %v, want ErrAllocatedServiceNameWithoutMethod", err)
			}
			var valErr *pluginsdk.ValidationError
			if !errors.As(err, &valErr) || valErr.FieldName != "allocated_service_name" {
				t.Errorf("want *ValidationError for allocated_service_name, got %T (%v)", err, err)
			}
		})
	}
}

const (
	principalEntry  = `{"key":"Principal","value":{"Type":"User","Name":"Alex Example","Email":"alex@example.test"}}`
	credentialEntry = `{"key":"Credential","value":{"Type":"API Key","Name":"ci-key"}}`
)

// requesterCase is one requester_details input with the IDs set beside it.
type requesterCase struct {
	name        string
	principalID string
	credID      string
	details     string
	missing     bool   // want ErrRequesterDetailsMissing rather than ErrInvalidRequesterDetails
	reason      string // text the error's Constraint must contain
}

func validRequesterCases() []requesterCase {
	return []requesterCase{
		{name: "principal and credential", principalID: "user-0001", credID: "key-0001",
			details: "[" + principalEntry + "," + credentialEntry + "]"},
		{name: "principal type only", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Type":"User"}}]`},
		{name: "custom entry without IDs",
			details: `[{"key":"x_Agent","value":{"x_Model":"m-1"}}]`},
		{name: "whitespace between tokens", principalID: "user-0001",
			details: " [ {\n\"key\" : \"Principal\" ,\t\"value\" : { \"Type\" : \"User\" } } ] "},
		{name: "custom value property types", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Type":"User","x_Str":"a","x_Num":1.5,"x_Bool":true,` +
				`"x_Obj":{"a":1},"x_Arr":[1,"b"]}}]`},
		{name: "credential only", credID: "key-0001", details: "[" + credentialEntry + "]"},
	}
}

func invalidRequesterCases() []requesterCase {
	p := `{"key":"Principal","value":{"Type":"User"}}`
	return []requesterCase{
		{
			name:        "V2 principal without details",
			principalID: "user-0001",
			missing:     true,
			reason:      "required when principal_id or credential_id is set",
		},
		{
			name:    "V2 credential without details",
			credID:  "key-0001",
			missing: true,
			reason:  "required when principal_id or credential_id is set",
		},
		{name: "V3 not JSON", principalID: "user-0001", details: `Principal=Alex`, reason: "must be a JSON array"},
		{
			name:        "V3 invalid UTF-8 in a string",
			principalID: "user-0001",
			details:     "[{\"key\":\"Principal\",\"value\":{\"Name\":\"\xff\"}}]",
			reason:      "must be valid UTF-8",
		},
		{name: "V3 truncated", principalID: "user-0001", details: `[` + p, reason: "must be a JSON array"},
		{name: "V3 object", principalID: "user-0001", details: p, reason: "must be a JSON array"},
		{name: "V3 null", principalID: "user-0001", details: `null`, reason: "must be a JSON array"},
		{name: "V3 empty array", details: `[]`, reason: "must hold at least one entry"},
		{name: "V3 two values", principalID: "user-0001", details: `[` + p + `][]`, reason: "must be a JSON array"},
		{name: "V4 entry not an object", details: `["Principal"]`, reason: "entry 0: must be a JSON object"},
		{name: "V4 missing key", details: `[{"value":{"Type":"User"}}]`, reason: "exactly the members"},
		{
			name:        "V4 missing value",
			principalID: "user-0001",
			details:     `[{"key":"Principal"}]`,
			reason:      "exactly the members",
		},
		{name: "V4 extra member", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Type":"User"},"note":"x"}]`, reason: "exactly the members"},
		{
			name:    "V4 key not a string",
			details: `[{"key":1,"value":{"Type":"User"}}]`,
			reason:  "entry 0: key must be a string",
		},
		{
			name:        "V5 lowercase key",
			principalID: "user-0001",
			details:     `[{"key":"principal","value":{"Type":"User"}}]`,
			reason:      "key must be",
		},
		{
			name:    "V5 custom key lowercase after prefix",
			details: `[{"key":"x_lower","value":{"Type":"User"}}]`,
			reason:  "key must be",
		},
		{name: "V5 wrong prefix", details: `[{"key":"y_Agent","value":{"Type":"User"}}]`, reason: "key must be"},
		{name: "V5 bare prefix", details: `[{"key":"x_","value":{"Type":"User"}}]`, reason: "key must be"},
		{
			name:    "V5 custom key punctuation",
			details: `[{"key":"x_Agent-1","value":{"Type":"User"}}]`,
			reason:  "key must be",
		},
		{
			name:        "V6 repeated key",
			principalID: "user-0001",
			details:     `[` + p + `,` + p + `]`,
			reason:      "entry 1: key repeats an earlier entry",
		},
		{
			name:    "V7 principal entry without principal_id",
			details: `[` + p + `]`,
			reason:  "a Principal entry requires principal_id",
		},
		{
			name:        "V7 credential entry without credential_id",
			principalID: "user-0001",
			details:     `[` + p + `,` + credentialEntry + `]`,
			reason:      "entry 1: a Credential entry requires credential_id",
		},
		{
			name:        "V8 value not an object",
			principalID: "user-0001",
			details:     `[{"key":"Principal","value":"User"}]`,
			reason:      "value must be a JSON object",
		},
		{
			name:        "V8 empty value",
			principalID: "user-0001",
			details:     `[{"key":"Principal","value":{}}]`,
			reason:      "value must have at least one property",
		},
		{name: "V9 Name a number", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Name":42}}]`, reason: "must be strings"},
		{name: "V9 Email null", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Email":null}}]`, reason: "must be strings"},
		{name: "V10 unknown property", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Phone":"555"}}]`, reason: "value properties must be Type"},
		{name: "V10 custom property null", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"x_Custom":null}}]`, reason: "must not be null"},
		{name: "V10 custom property lowercase", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"x_custom":"a"}}]`, reason: "value properties must be Type"},
		{name: "V4 repeated member hides a second key", credID: "key-0001",
			details: `[{"key":"Principal","key":"Credential","value":{"Type":"User"}}]`,
			reason:  "entry 0: must not repeat a member name"},
		{name: "V8 repeated value property", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Type":"User","Type":"Service"}}]`,
			reason:  "value must not repeat a property name"},
		{name: "V8 repeated custom property hides null", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"x_Team":"a","x_Team":null}}]`,
			reason:  "value must not repeat a property name"},
	}
}

func requesterRecord(c requesterCase) *pbc.FocusCostRecord {
	record := createValidFocusRecord()
	record.PrincipalId = c.principalID
	record.CredentialId = c.credID
	record.RequesterDetails = c.details
	return record
}

func TestValidateFocusRecord_RequesterDetailsValid(t *testing.T) {
	for _, c := range validRequesterCases() {
		t.Run(c.name, func(t *testing.T) {
			if err := pluginsdk.ValidateFocusRecord(requesterRecord(c)); err != nil {
				t.Fatalf("ValidateFocusRecord: %v", err)
			}
		})
	}
}

func TestValidateFocusRecord_RequesterDetailsInvalid(t *testing.T) {
	for _, c := range invalidRequesterCases() {
		t.Run(c.name, func(t *testing.T) {
			err := pluginsdk.ValidateFocusRecord(requesterRecord(c))
			want := pluginsdk.ErrInvalidRequesterDetails
			if c.missing {
				want = pluginsdk.ErrRequesterDetailsMissing
			}
			if !errors.Is(err, want) {
				t.Fatalf("error = %v, want %v", err, want)
			}
			var valErr *pluginsdk.ValidationError
			if !errors.As(err, &valErr) || valErr.FieldName != "requester_details" {
				t.Fatalf("want *ValidationError for requester_details, got %T (%v)", err, err)
			}
			if valErr.ActualValue != "" {
				t.Errorf("ActualValue = %q, want empty: the value must never be echoed", valErr.ActualValue)
			}
			if !strings.Contains(valErr.Constraint, c.reason) {
				t.Errorf("Constraint = %q, want it to contain %q", valErr.Constraint, c.reason)
			}
		})
	}
}

// TestValidateFocusRecord_RequesterDetailsOneError checks that a malformed value
// yields one requester_details error, not one per failing rule.
func TestValidateFocusRecord_RequesterDetailsOneError(t *testing.T) {
	record := createValidFocusRecord()
	record.RequesterDetails = `[{"key":"principal","value":{}},{"key":"principal","value":5}]`
	errs := pluginsdk.ValidateFocusRecordWithOptions(record, pluginsdk.ValidationOptions{
		Mode: pluginsdk.ValidationModeAggregate,
	})
	count := 0
	for _, err := range errs {
		var valErr *pluginsdk.ValidationError
		if errors.As(err, &valErr) && valErr.FieldName == "requester_details" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("requester_details errors = %d, want 1 (%v)", count, errs)
	}
}

// TestValidateFocusRecord_RequesterDetailsNeverQuoted checks FR-008: no error text
// carries any part of the value, so a person's name or email never reaches a log.
func TestValidateFocusRecord_RequesterDetailsNeverQuoted(t *testing.T) {
	secrets := []string{"Alex Example", "alex@example.test", "ci-key", "Phone", "555", "x_lower", "y_Agent"}
	cases := append(invalidRequesterCases(),
		requesterCase{name: "valid entries, V7 failure", details: "[" + principalEntry + "," + credentialEntry + "]"})
	for _, c := range cases {
		err := pluginsdk.ValidateFocusRecord(requesterRecord(c))
		if err == nil {
			t.Fatalf("%s: want an error", c.name)
		}
		for _, secret := range secrets {
			if strings.Contains(err.Error(), secret) {
				t.Errorf("%s: error %q quotes %q from the input", c.name, err.Error(), secret)
			}
		}
	}
}

// TestValidateFocusRecord_Focus14And15Modes checks that aggregate mode reports a FOCUS 1.4
// error and both FOCUS 1.5 errors in rule order, and fail-fast mode stops at the first.
func TestValidateFocusRecord_Focus14And15Modes(t *testing.T) {
	record := createValidFocusRecord()
	record.InvoiceId = ""
	record.InvoiceDetailId = "INV-1-L1"
	record.AllocatedMethodId = ""
	record.AllocatedServiceName = "Compute"
	record.PrincipalId = "user-0001"

	fieldNames := func(errs []error) []string {
		names := make([]string, 0, len(errs))
		for _, err := range errs {
			var valErr *pluginsdk.ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("want *ValidationError, got %T (%v)", err, err)
			}
			names = append(names, valErr.FieldName)
		}
		return names
	}

	aggregate := pluginsdk.ValidateFocusRecordWithOptions(record, pluginsdk.ValidationOptions{
		Mode: pluginsdk.ValidationModeAggregate,
	})
	want := []string{"invoice_id", "allocated_service_name", "requester_details"}
	if got := fieldNames(aggregate); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("aggregate fields = %v, want %v", got, want)
	}

	failFast := pluginsdk.ValidateFocusRecordWithOptions(record, pluginsdk.ValidationOptions{
		Mode: pluginsdk.ValidationModeFailFast,
	})
	if got := fieldNames(failFast); len(got) != 1 || got[0] != "invoice_id" {
		t.Errorf("fail-fast fields = %v, want [invoice_id]", got)
	}
}
