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
	missing     bool // want ErrRequesterDetailsMissing rather than ErrInvalidRequesterDetails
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
		{name: "V2 principal without details", principalID: "user-0001", missing: true},
		{name: "V2 credential without details", credID: "key-0001", missing: true},
		{name: "V3 not JSON", principalID: "user-0001", details: `Principal=Alex`},
		{name: "V3 truncated", principalID: "user-0001", details: `[` + p},
		{name: "V3 object", principalID: "user-0001", details: p},
		{name: "V3 null", principalID: "user-0001", details: `null`},
		{name: "V3 empty array", details: `[]`},
		{name: "V3 two values", principalID: "user-0001", details: `[` + p + `][]`},
		{name: "V4 entry not an object", details: `["Principal"]`},
		{name: "V4 missing key", details: `[{"value":{"Type":"User"}}]`},
		{name: "V4 missing value", principalID: "user-0001", details: `[{"key":"Principal"}]`},
		{name: "V4 extra member", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Type":"User"},"note":"x"}]`},
		{name: "V4 key not a string", details: `[{"key":1,"value":{"Type":"User"}}]`},
		{name: "V5 lowercase key", principalID: "user-0001", details: `[{"key":"principal","value":{"Type":"User"}}]`},
		{name: "V5 custom key lowercase after prefix", details: `[{"key":"x_lower","value":{"Type":"User"}}]`},
		{name: "V5 wrong prefix", details: `[{"key":"y_Agent","value":{"Type":"User"}}]`},
		{name: "V5 bare prefix", details: `[{"key":"x_","value":{"Type":"User"}}]`},
		{name: "V5 custom key punctuation", details: `[{"key":"x_Agent-1","value":{"Type":"User"}}]`},
		{name: "V6 repeated key", principalID: "user-0001", details: `[` + p + `,` + p + `]`},
		{name: "V7 principal entry without principal_id", details: `[` + p + `]`},
		{name: "V7 credential entry without credential_id", principalID: "user-0001",
			details: `[` + p + `,` + credentialEntry + `]`},
		{name: "V8 value not an object", principalID: "user-0001", details: `[{"key":"Principal","value":"User"}]`},
		{name: "V8 empty value", principalID: "user-0001", details: `[{"key":"Principal","value":{}}]`},
		{name: "V9 Name a number", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Name":42}}]`},
		{name: "V9 Email null", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Email":null}}]`},
		{name: "V10 unknown property", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"Phone":"555"}}]`},
		{name: "V10 custom property null", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"x_Custom":null}}]`},
		{name: "V10 custom property lowercase", principalID: "user-0001",
			details: `[{"key":"Principal","value":{"x_custom":"a"}}]`},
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
