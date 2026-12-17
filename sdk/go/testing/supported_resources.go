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

import (
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/registry"
)

const (
	// minAdvertisedRegionRunes and maxAdvertisedRegionRunes match the manifest
	// schema's regions items. They are characters, not bytes, and they are not
	// the 64-byte limit on ResourceDescriptor.region.
	minAdvertisedRegionRunes = 2
	maxAdvertisedRegionRunes = 30
)

// MaxSupportedResourceTypes is the most resource_types entries one cloud may list
// in GetPluginInfoResponse.supported_resources. It bounds the work a host does
// per resource.
const MaxSupportedResourceTypes = 1024

// ErrInvalidSupportedResources is wrapped by every ValidateSupportedResources failure.
var ErrInvalidSupportedResources = errors.New("invalid supported resources")

// ErrInvalidSupportedLifecycle is wrapped by every ValidateSupportedLifecycle failure.
var ErrInvalidSupportedLifecycle = errors.New("invalid supported lifecycle")

// ErrInvalidSupportedVulnerabilities is wrapped by every ValidateSupportedVulnerabilities failure.
var ErrInvalidSupportedVulnerabilities = errors.New("invalid supported vulnerabilities")

// coverageField names one plugin-info coverage map. Its name prefixes every error
// it reports, and its sentinel is what those errors wrap.
type coverageField struct {
	name     string
	sentinel error
}

type coverageError struct {
	msg      string
	sentinel error
}

func (e *coverageError) Error() string { return e.msg }

func (e *coverageError) Unwrap() error { return e.sentinel }

func (c coverageField) errorf(format string, args ...any) error {
	return &coverageError{msg: c.name + fmt.Sprintf(format, args...), sentinel: c.sentinel}
}

// ValidateSupportedResources checks a GetPluginInfoResponse.supported_resources
// map against the plugin's providers list. A nil or empty map is valid and
// allocates nothing. Keys must be known providers and, unless providers is empty
// or holds "*", appear in providers. Each present key needs 1 to
// MaxSupportedResourceTypes unique resource_types entries of 1 to 256 bytes from
// [A-Za-z0-9_:/*?-], starting with a letter, "*", or "?". billing_modes, when
// set, are unique manifest billing modes. regions, when set, are 2 to 30
// characters, unique, and at most MaxSupportedResourceTypes. An empty list is no
// hint for that dimension. Keys are checked in ValidProviders order and the first
// failure is returned. Every failure wraps ErrInvalidSupportedResources and names
// the cloud and, where there is one, the entry.
func ValidateSupportedResources(resources map[string]*pbc.ProviderResources, providers []string) error {
	return validateCoverage(
		coverageField{"supported_resources", ErrInvalidSupportedResources}, resources, providers, true,
	)
}

// ValidateSupportedLifecycle checks a GetPluginInfoResponse.supported_lifecycle map.
// It applies the ValidateSupportedResources resource-type rules without the providers
// subset rule: a source may cover keys outside the plugin's providers. billing_modes
// and regions must be empty. Failures wrap ErrInvalidSupportedLifecycle.
func ValidateSupportedLifecycle(resources map[string]*pbc.ProviderResources) error {
	return validateCoverage(
		coverageField{"supported_lifecycle", ErrInvalidSupportedLifecycle}, resources, nil, false,
	)
}

// ValidateSupportedVulnerabilities checks a GetPluginInfoResponse.supported_vulnerabilities
// map with the same rules as ValidateSupportedLifecycle. Failures wrap
// ErrInvalidSupportedVulnerabilities.
func ValidateSupportedVulnerabilities(resources map[string]*pbc.ProviderResources) error {
	return validateCoverage(
		coverageField{"supported_vulnerabilities", ErrInvalidSupportedVulnerabilities}, resources, nil, false,
	)
}

func validateCoverage(
	c coverageField, resources map[string]*pbc.ProviderResources, providers []string, filters bool,
) error {
	if len(resources) == 0 {
		return nil
	}
	for provider := range resources {
		if !isValidProvider(provider) {
			return c.errorf("[%q]: unknown provider", lowestUnknownProvider(resources))
		}
	}
	restricted := len(providers) > 0 && !slices.Contains(providers, "*")
	for _, provider := range ValidProviders {
		if _, ok := resources[provider]; ok && restricted && !slices.Contains(providers, provider) {
			return c.errorf("[%q]: provider not in providers", provider)
		}
	}
	for _, provider := range ValidProviders {
		entry, ok := resources[provider]
		if !ok {
			continue
		}
		if err := validateProviderResources(c, provider, entry, filters); err != nil {
			return err
		}
	}
	return nil
}

func lowestUnknownProvider(resources map[string]*pbc.ProviderResources) string {
	lowest, found := "", false
	for provider := range resources {
		if isValidProvider(provider) {
			continue
		}
		if !found || provider < lowest {
			lowest, found = provider, true
		}
	}
	return lowest
}

func validateProviderResources(
	c coverageField, provider string, entry *pbc.ProviderResources, filters bool,
) error {
	types := entry.GetResourceTypes()
	switch {
	case len(types) == 0:
		return c.errorf("[%q]: no resource_types", provider)
	case len(types) > MaxSupportedResourceTypes:
		return c.errorf("[%q]: more than %d resource_types",
			provider, MaxSupportedResourceTypes)
	case !filters && len(entry.GetBillingModes()) > 0:
		return c.errorf("[%q].billing_modes: must be empty", provider)
	case !filters && len(entry.GetRegions()) > 0:
		return c.errorf("[%q].regions: must be empty", provider)
	}
	for i, pattern := range types {
		if problem := resourceTypePatternProblem(pattern); problem != patternOK {
			return c.errorf("[%q].resource_types[%d]: %s",
				provider, i, problem.describe(pattern))
		}
	}
	if i, first, dup := findDuplicate(types, identityString); dup {
		return c.errorf("[%q].resource_types[%d]: duplicate of resource_types[%d]",
			provider, i, first)
	}
	if !filters {
		return nil
	}
	if err := validateBillingModeHint(c, provider, entry.GetBillingModes()); err != nil {
		return err
	}
	return validateRegionHint(c, provider, entry.GetRegions())
}

func validateBillingModeHint(c coverageField, provider string, modes []string) error {
	if len(modes) == 0 {
		return nil
	}
	limit := len(registry.AllManifestBillingModes())
	if len(modes) > limit {
		return c.errorf("[%q].billing_modes: more than %d billing_modes", provider, limit)
	}
	for i, mode := range modes {
		if !registry.IsValidManifestBillingMode(mode) {
			return c.errorf("[%q].billing_modes[%d]: %q is not a billing mode", provider, i, mode)
		}
	}
	if i, first, dup := findDuplicate(modes, identityString); dup {
		return c.errorf("[%q].billing_modes[%d]: duplicate of billing_modes[%d]", provider, i, first)
	}
	return nil
}

func validateRegionHint(c coverageField, provider string, regions []string) error {
	if len(regions) == 0 {
		return nil
	}
	if len(regions) > MaxSupportedResourceTypes {
		return c.errorf("[%q].regions: more than %d regions", provider, MaxSupportedResourceTypes)
	}
	for i, region := range regions {
		n := utf8.RuneCountInString(region)
		if n < minAdvertisedRegionRunes || n > maxAdvertisedRegionRunes {
			return c.errorf("[%q].regions[%d]: must be %d to %d characters",
				provider, i, minAdvertisedRegionRunes, maxAdvertisedRegionRunes)
		}
	}
	if i, first, dup := findDuplicate(regions, identityString); dup {
		return c.errorf("[%q].regions[%d]: duplicate of regions[%d]", provider, i, first)
	}
	return nil
}

// AdvertisesSupportedResource reports whether a host should ask Supports about a
// resource. It is true when resources is empty or has no key for provider. It is
// false when the cloud is listed and no resource type matches, or the request
// names a region or billing mode that a non-empty list excludes. An empty region
// or billingMode does not exclude the plugin, and an empty list is no hint for
// that dimension. Supports stays final. It does not allocate.
func AdvertisesSupportedResource(
	resources map[string]*pbc.ProviderResources, provider, resourceType, region, billingMode string,
) bool {
	if len(resources) == 0 {
		return true
	}
	entry, ok := resources[provider]
	if !ok {
		return true
	}
	return supportedEntryAllows(entry, resourceType, region, billingMode)
}

func supportedEntryAllows(entry *pbc.ProviderResources, resourceType, region, billingMode string) bool {
	if !resourceTypeListed(entry.GetResourceTypes(), resourceType) {
		return false
	}
	return dimensionListed(entry.GetRegions(), region) && dimensionListed(entry.GetBillingModes(), billingMode)
}

func resourceTypeListed(patterns []string, resourceType string) bool {
	for _, pattern := range patterns {
		if MatchResourceTypePattern(pattern, resourceType) {
			return true
		}
	}
	return false
}

// dimensionListed is true when the request omitted the dimension or the plugin
// gave no hint. A named value must appear exactly in values.
func dimensionListed(values []string, requested string) bool {
	if requested == "" || len(values) == 0 {
		return true
	}
	return slices.Contains(values, requested)
}

func identityString(s string) string { return s }

type patternProblem int

const (
	patternOK patternProblem = iota
	patternEmpty
	patternTooLong
	patternBadFirst
	patternBadCharacter
)

func (p patternProblem) describe(pattern string) string {
	switch p {
	case patternEmpty:
		return "empty"
	case patternTooLong:
		return fmt.Sprintf("longer than %d bytes", MaxResourceTypeLength)
	case patternBadFirst:
		return `must start with a letter, "*", or "?"`
	case patternBadCharacter:
		return fmt.Sprintf("invalid character in %q", pattern)
	case patternOK:
	}
	return ""
}

func resourceTypePatternProblem(pattern string) patternProblem {
	switch {
	case pattern == "":
		return patternEmpty
	case len(pattern) > MaxResourceTypeLength:
		return patternTooLong
	}
	if first := pattern[0]; !isASCIILetter(first) && first != '*' && first != '?' {
		if !isPatternByte(first) {
			return patternBadCharacter
		}
		return patternBadFirst
	}
	for i := 1; i < len(pattern); i++ {
		if !isPatternByte(pattern[i]) {
			return patternBadCharacter
		}
	}
	return patternOK
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isPatternByte(b byte) bool {
	if isASCIILetter(b) || (b >= '0' && b <= '9') {
		return true
	}
	switch b {
	case '_', '-', ':', '/', '*', '?':
		return true
	}
	return false
}

// MatchResourceTypePattern reports whether resourceType matches pattern, the
// grammar of GetPluginInfoResponse.supported_resources entries. "*" matches any
// run of characters, including an empty run, "/", and ":"; "?" matches exactly
// one Unicode code point; every other character matches itself, case-sensitively.
// The whole resource type must match the whole pattern. It does not validate the
// pattern, answers for any input, and does not allocate.
func MatchResourceTypePattern(pattern, resourceType string) bool {
	p, s := 0, 0
	starP, starS := -1, 0
	for s < len(resourceType) {
		if p < len(pattern) {
			switch pattern[p] {
			case '*':
				starP, starS = p, s
				p++
				continue
			case '?':
				_, width := utf8.DecodeRuneInString(resourceType[s:])
				p++
				s += width
				continue
			default:
				_, pw := utf8.DecodeRuneInString(pattern[p:])
				_, sw := utf8.DecodeRuneInString(resourceType[s:])
				if pw == sw && pattern[p:p+pw] == resourceType[s:s+sw] {
					p += pw
					s += sw
					continue
				}
			}
		}
		if starP < 0 {
			return false
		}
		_, width := utf8.DecodeRuneInString(resourceType[starS:])
		starS += width
		s = starS
		p = starP + 1
	}
	for p < len(pattern) && pattern[p] == '*' {
		p++
	}
	return p == len(pattern)
}
