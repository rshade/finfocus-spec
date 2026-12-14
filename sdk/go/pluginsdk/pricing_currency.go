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

import plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"

// IsValidPricingCurrency reports whether code is a valid FOCUS 1.5 PricingCurrency:
// an active ISO 4217 code or a consumption currency that is not a case variant of an
// ISO code. An empty code is not valid: pricing_currency is nullable, so treat empty
// as null before calling, as ValidateFocusRecord does. See
// plugintesting.IsValidPricingCurrency for the rule. It does not allocate.
func IsValidPricingCurrency(code string) bool {
	return plugintesting.IsValidPricingCurrency(code)
}
