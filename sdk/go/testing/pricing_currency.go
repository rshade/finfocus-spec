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

package testing

import "github.com/rshade/finfocus-spec/sdk/go/currency"

// isoCodeLength is the length of an ISO 4217 alphabetic code.
const isoCodeLength = 3

// IsValidPricingCurrency reports whether code is a valid FOCUS 1.5 PricingCurrency:
// an active ISO 4217 code (a national currency) or a consumption currency such as
// "Credits". FOCUS 1.5 CurrencyFormat forbids a consumption currency from using an ISO
// 4217 code, so a three-letter value whose upper-case form is an ISO code ("usd",
// "Usd") is rejected as a mistyped national currency. An empty value is not valid;
// callers treat empty as null before calling. BillingCurrency stays ISO 4217 only.
//
// It does not allocate.
func IsValidPricingCurrency(code string) bool {
	if currency.IsValid(code) {
		return true
	}
	if code == "" {
		return false
	}
	if len(code) != isoCodeLength {
		return true
	}
	var upper [isoCodeLength]byte
	for i := range isoCodeLength {
		c := code[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		upper[i] = c
	}
	return !currency.IsValid(string(upper[:]))
}
