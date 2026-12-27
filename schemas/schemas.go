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

// Package schemas embeds the published PricingSpec JSON schema, so that Go code validates against the same file as every
// other consumer.
package schemas

import _ "embed"

//go:embed pricing_spec.schema.json
var pricingSpec string

// PricingSpec returns the JSON schema for PricingSpec documents.
func PricingSpec() string {
	return pricingSpec
}
