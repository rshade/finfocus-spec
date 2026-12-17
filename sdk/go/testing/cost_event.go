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
	"cmp"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/rshade/finfocus-spec/sdk/go/currency"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	// MaxCostEventIDBytes is the maximum allowed byte length of CostEvent.id.
	MaxCostEventIDBytes = 256
	// MaxCostEventFilterBytes is the maximum allowed byte length of
	// ListCostEventsRequest.provider and ListCostEventsRequest.account_id.
	MaxCostEventFilterBytes = 256

	costEventCursorSep  = "\x00"
	cursorDecimalBase   = 10
	cursorSecondsBitLen = 64
	cursorNanosBitLen   = 32
)

var (
	// ErrInvalidCostEvent is wrapped by every ValidateCostEvent failure.
	ErrInvalidCostEvent = errors.New("invalid cost event")
	// ErrInvalidListCostEventsRequest is wrapped by every
	// ValidateListCostEventsRequest and PaginateCostEvents failure.
	ErrInvalidListCostEventsRequest = errors.New("invalid list cost events request")
	// ErrInvalidListCostEventsResponse is wrapped by every
	// ValidateListCostEventsResponse failure.
	ErrInvalidListCostEventsResponse = errors.New("invalid list cost events response")
)

// ValidateCostEvent returns nil if e is a well-formed CostEvent.
// Required fields are id (non-blank, <= MaxCostEventIDBytes), type (known and not
// UNSPECIFIED), occurred_at (valid timestamp), title (non-blank), and source
// (non-blank). Optional fields are checked when set: severity must be known,
// observed_at must be a valid timestamp, amount and threshold_amount must be
// finite and non-negative (requiring a valid ISO 4217 currency), currency must
// be valid ISO 4217 whenever non-empty, and usage_amount must be finite and
// non-negative (requiring a non-blank usage_unit).
//
// Failures wrap ErrInvalidCostEvent and carry codes.InvalidArgument. A valid
// event allocates nothing.
func ValidateCostEvent(e *pbc.CostEvent) error {
	if err := costEventProblem(e); err != nil {
		return newInvalidArgument(ErrInvalidCostEvent, "%v", err)
	}
	return nil
}

func costEventProblem(e *pbc.CostEvent) error {
	if e == nil {
		return errors.New("cost event is nil")
	}
	if err := costEventIdentityProblem(e); err != nil {
		return err
	}
	if err := costEventTimestampsProblem(e); err != nil {
		return err
	}
	return costEventAmountsProblem(e)
}

func costEventIdentityProblem(e *pbc.CostEvent) error {
	id := e.GetId()
	if strings.TrimSpace(id) == "" {
		return errors.New("id is required and must be non-blank")
	}
	if len(id) > MaxCostEventIDBytes {
		return fmt.Errorf("id must be at most %d bytes, got %d", MaxCostEventIDBytes, len(id))
	}
	if !isValidCostEventType(e.GetType()) {
		return fmt.Errorf("type must be a known non-unspecified CostEventType, got %d", int32(e.GetType()))
	}
	if !isKnownCostEventSeverity(e.GetSeverity()) {
		return fmt.Errorf("severity must be a known CostEventSeverity, got %d", int32(e.GetSeverity()))
	}
	if strings.TrimSpace(e.GetTitle()) == "" {
		return errors.New("title is required and must be non-blank")
	}
	if strings.TrimSpace(e.GetSource()) == "" {
		return errors.New("source is required and must be non-blank")
	}
	return nil
}

func costEventTimestampsProblem(e *pbc.CostEvent) error {
	occurredAt := e.GetOccurredAt()
	if occurredAt == nil {
		return errors.New("occurred_at is required")
	}
	if err := occurredAt.CheckValid(); err != nil {
		return fmt.Errorf("occurred_at: %w", err)
	}
	if observedAt := e.GetObservedAt(); observedAt != nil {
		if err := observedAt.CheckValid(); err != nil {
			return fmt.Errorf("observed_at: %w", err)
		}
	}
	return nil
}

func costEventAmountsProblem(e *pbc.CostEvent) error {
	if e.Amount != nil {
		if err := quantityProblem("amount", e.GetAmount()); err != nil {
			return err
		}
	}
	if e.ThresholdAmount != nil {
		if err := quantityProblem("threshold_amount", e.GetThresholdAmount()); err != nil {
			return err
		}
	}
	curr := e.GetCurrency()
	if (e.Amount != nil || e.ThresholdAmount != nil) && curr == "" {
		return errors.New("currency is required when amount or threshold_amount is set")
	}
	if curr != "" && !currency.IsValid(curr) {
		return fmt.Errorf("currency must be a valid ISO 4217 code, got %q", curr)
	}
	if e.UsageAmount != nil {
		if err := quantityProblem("usage_amount", e.GetUsageAmount()); err != nil {
			return err
		}
		if strings.TrimSpace(e.GetUsageUnit()) == "" {
			return errors.New("usage_unit is required when usage_amount is set")
		}
	}
	return nil
}

func isValidCostEventType(t pbc.CostEventType) bool {
	switch t {
	case pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
		pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE,
		pbc.CostEventType_COST_EVENT_TYPE_ANOMALY_DETECTED,
		pbc.CostEventType_COST_EVENT_TYPE_ANOMALY_RESOLVED,
		pbc.CostEventType_COST_EVENT_TYPE_COMMITMENT_EXPIRY,
		pbc.CostEventType_COST_EVENT_TYPE_OTHER:
		return true
	case pbc.CostEventType_COST_EVENT_TYPE_UNSPECIFIED:
		return false
	default:
		return false
	}
}

func isKnownCostEventSeverity(s pbc.CostEventSeverity) bool {
	switch s {
	case pbc.CostEventSeverity_COST_EVENT_SEVERITY_UNSPECIFIED,
		pbc.CostEventSeverity_COST_EVENT_SEVERITY_INFO,
		pbc.CostEventSeverity_COST_EVENT_SEVERITY_WARNING,
		pbc.CostEventSeverity_COST_EVENT_SEVERITY_CRITICAL:
		return true
	default:
		return false
	}
}

// ValidateListCostEventsRequest returns nil if req is a well-formed
// ListCostEventsRequest. A nil request or negative page_size is invalid.
// Each of since and until is checked for timestamp validity when set, and when
// both are set, until must be strictly after since. Every types entry must be
// a known, non-UNSPECIFIED CostEventType, min_severity must be known, and
// provider/account_id must be at most MaxCostEventFilterBytes bytes.
//
// Failures wrap ErrInvalidListCostEventsRequest and carry codes.InvalidArgument.
// A valid request allocates nothing.
func ValidateListCostEventsRequest(req *pbc.ListCostEventsRequest) error {
	if req == nil {
		return newInvalidArgument(ErrInvalidListCostEventsRequest, "request is nil")
	}
	if req.GetPageSize() < 0 {
		return newInvalidArgument(ErrInvalidListCostEventsRequest,
			"page_size must not be negative, got %d", req.GetPageSize())
	}
	if err := validateCostEventWindow(req.GetSince(), req.GetUntil()); err != nil {
		return err
	}
	for i, t := range req.GetTypes() {
		if !isValidCostEventType(t) {
			return newInvalidArgument(ErrInvalidListCostEventsRequest,
				"types[%d]: must be a known non-unspecified CostEventType, got %d", i, int32(t))
		}
	}
	if !isKnownCostEventSeverity(req.GetMinSeverity()) {
		return newInvalidArgument(ErrInvalidListCostEventsRequest,
			"min_severity must be a known CostEventSeverity, got %d", int32(req.GetMinSeverity()))
	}
	if len(req.GetProvider()) > MaxCostEventFilterBytes {
		return newInvalidArgument(ErrInvalidListCostEventsRequest,
			"provider must be at most %d bytes, got %d", MaxCostEventFilterBytes, len(req.GetProvider()))
	}
	if len(req.GetAccountId()) > MaxCostEventFilterBytes {
		return newInvalidArgument(ErrInvalidListCostEventsRequest,
			"account_id must be at most %d bytes, got %d", MaxCostEventFilterBytes, len(req.GetAccountId()))
	}
	return nil
}

func validateCostEventWindow(since, until *timestamppb.Timestamp) error {
	if since != nil {
		if err := since.CheckValid(); err != nil {
			return newInvalidArgument(ErrInvalidListCostEventsRequest, "since: %v", err)
		}
	}
	if until != nil {
		if err := until.CheckValid(); err != nil {
			return newInvalidArgument(ErrInvalidListCostEventsRequest, "until: %v", err)
		}
	}
	if since != nil && until != nil && !until.AsTime().After(since.AsTime()) {
		return newInvalidArgument(ErrInvalidListCostEventsRequest, "until must be after since")
	}
	return nil
}

// CostEventMatchesFilter reports whether e satisfies all filters of req:
// inclusive since and exclusive until bounds on occurred_at, OR-matching types,
// min_severity threshold, case-insensitive provider match, and exact account_id
// match. A nil event never matches; a nil request matches any non-nil event.
// It does not allocate.
func CostEventMatchesFilter(e *pbc.CostEvent, req *pbc.ListCostEventsRequest) bool {
	if e == nil {
		return false
	}
	if req == nil {
		return true
	}
	if !matchesTimeWindow(e.GetOccurredAt(), req.GetSince(), req.GetUntil()) {
		return false
	}
	if types := req.GetTypes(); len(types) > 0 && !slices.Contains(types, e.GetType()) {
		return false
	}
	if minSev := req.GetMinSeverity(); minSev != pbc.CostEventSeverity_COST_EVENT_SEVERITY_UNSPECIFIED &&
		e.GetSeverity() < minSev {
		return false
	}
	if p := req.GetProvider(); p != "" && !strings.EqualFold(p, e.GetProvider()) {
		return false
	}
	if acct := req.GetAccountId(); acct != "" && e.GetAccountId() != acct {
		return false
	}
	return true
}

func matchesTimeWindow(occurred, since, until *timestamppb.Timestamp) bool {
	if since == nil && until == nil {
		return true
	}
	if occurred == nil {
		return false
	}
	ts := occurred.AsTime()
	if since != nil && ts.Before(since.AsTime()) {
		return false
	}
	if until != nil && !ts.Before(until.AsTime()) {
		return false
	}
	return true
}

type costEventCursorKey struct {
	seconds int64
	nanos   int32
	id      string
}

// PaginateCostEvents returns one keyset-paginated slice of an already filtered,
// chronologically ordered event slice (sorted via SortCostEvents) and the
// opaque next_cursor (empty on the last page). Page size 0 defaults to
// DefaultPageSize (50) and values above MaxPageSize (1000) clamp to
// MaxPageSize.
//
// Cursors encode the last returned event's (occurred_at, id) key and the
// normalized request filters, so resuming continues strictly after that key even
// when earlier events expire upstream or new events arrive before the cursor,
// while replaying a cursor under different filters or page size fails with
// ErrInvalidListCostEventsRequest and codes.InvalidArgument.
func PaginateCostEvents(
	events []*pbc.CostEvent, req *pbc.ListCostEventsRequest,
) ([]*pbc.CostEvent, string, error) {
	if req == nil {
		return nil, "", newInvalidArgument(ErrInvalidListCostEventsRequest, "request is nil")
	}
	if req.GetPageSize() < 0 {
		return nil, "", newInvalidArgument(
			ErrInvalidListCostEventsRequest, "page_size must not be negative, got %d", req.GetPageSize(),
		)
	}
	scope := costEventScope(req)
	start := 0
	if cursor := req.GetCursor(); cursor != "" {
		key, err := decodeCostEventCursor(cursor, scope)
		if err != nil {
			return nil, "", newInvalidArgument(ErrInvalidListCostEventsRequest, "cursor is malformed: %v", err)
		}
		start = sort.Search(len(events), func(i int) bool {
			return compareCostEventToKey(events[i], key) > 0
		})
	}
	if start >= len(events) {
		return nil, "", nil
	}
	end := min(start+effectiveDatasetPageSize(req.GetPageSize()), len(events))
	page := events[start:end:end]
	next := ""
	if end < len(events) {
		next = encodeCostEventCursor(page[len(page)-1], scope)
	}
	return page, next, nil
}

func encodeCostEventCursor(last *pbc.CostEvent, scope string) string {
	ts := last.GetOccurredAt()
	payload := fmt.Sprintf(
		"%d:%d%s%q%s%s",
		ts.GetSeconds(), ts.GetNanos(), costEventCursorSep, last.GetId(), costEventCursorSep, scope,
	)
	return base64.StdEncoding.EncodeToString([]byte(payload))
}

func decodeCostEventCursor(cursor, scope string) (costEventCursorKey, error) {
	raw, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return costEventCursorKey{}, fmt.Errorf("invalid cursor encoding: %w", err)
	}
	tsPart, rest, found := strings.Cut(string(raw), costEventCursorSep)
	if !found {
		return costEventCursorKey{}, errors.New("invalid cursor structure")
	}
	idPart, tokenScope, found := strings.Cut(rest, costEventCursorSep)
	if !found {
		return costEventCursorKey{}, errors.New("invalid cursor structure")
	}
	if tokenScope != scope {
		return costEventCursorKey{}, errors.New("cursor was issued for other filters or page size")
	}
	secText, nanosText, found := strings.Cut(tsPart, ":")
	if !found {
		return costEventCursorKey{}, errors.New("invalid cursor timestamp")
	}
	sec, err := strconv.ParseInt(secText, cursorDecimalBase, cursorSecondsBitLen)
	if err != nil {
		return costEventCursorKey{}, fmt.Errorf("invalid cursor seconds: %w", err)
	}
	nanos64, err := strconv.ParseInt(nanosText, cursorDecimalBase, cursorNanosBitLen)
	if err != nil {
		return costEventCursorKey{}, fmt.Errorf("invalid cursor nanos: %w", err)
	}
	ts := &timestamppb.Timestamp{Seconds: sec, Nanos: int32(nanos64)}
	if err = ts.CheckValid(); err != nil {
		return costEventCursorKey{}, fmt.Errorf("invalid cursor timestamp: %w", err)
	}
	id, err := strconv.Unquote(idPart)
	if err != nil {
		return costEventCursorKey{}, fmt.Errorf("invalid cursor event id: %w", err)
	}
	return costEventCursorKey{seconds: sec, nanos: int32(nanos64), id: id}, nil
}

func compareCostEventToKey(ev *pbc.CostEvent, key costEventCursorKey) int {
	ts := ev.GetOccurredAt()
	return cmp.Or(
		cmp.Compare(ts.GetSeconds(), key.seconds),
		cmp.Compare(ts.GetNanos(), key.nanos),
		cmp.Compare(ev.GetId(), key.id),
	)
}

func costEventScope(req *pbc.ListCostEventsRequest) string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(effectiveDatasetPageSize(req.GetPageSize())))
	b.WriteByte(' ')
	writeTimestampScope(&b, req.GetSince())
	b.WriteByte(' ')
	writeTimestampScope(&b, req.GetUntil())
	b.WriteByte(' ')

	if len(req.GetTypes()) > 0 {
		sorted := slices.Clone(req.GetTypes())
		slices.Sort(sorted)
		sorted = slices.Compact(sorted)
		for i, t := range sorted {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.Itoa(int(t)))
		}
	}

	fmt.Fprintf(&b, " %d %q %q", int32(req.GetMinSeverity()), strings.ToLower(req.GetProvider()), req.GetAccountId())
	return b.String()
}

func writeTimestampScope(b *strings.Builder, ts *timestamppb.Timestamp) {
	if ts == nil {
		b.WriteByte('-')
		return
	}
	fmt.Fprintf(b, "%d:%d", ts.GetSeconds(), ts.GetNanos())
}

// ValidateListCostEventsResponse returns nil if resp is a valid answer to req:
// resp is non-nil, carries no more than the effective page size events, does not
// repeat a non-empty request cursor as next_cursor, has all non-nil valid events
// matching req's filters, orders events strictly by (occurred_at ASC, id ASC),
// and contains no duplicate event IDs. A nil req is treated as an empty request.
//
// Failures wrap ErrInvalidListCostEventsResponse (an invalid event also wraps
// ErrInvalidCostEvent) and carry codes.InvalidArgument. Valid pages of up to 64
// events allocate nothing; larger pages use one map for the duplicate check.
func ValidateListCostEventsResponse(
	req *pbc.ListCostEventsRequest, resp *pbc.ListCostEventsResponse,
) error {
	if resp == nil {
		return newInvalidArgument(ErrInvalidListCostEventsResponse, "response is nil")
	}
	events := resp.GetEvents()
	if err := checkPageBound(ErrInvalidListCostEventsResponse, "events", len(events), req.GetPageSize()); err != nil {
		return err
	}
	if reqCursor := req.GetCursor(); reqCursor != "" && resp.GetNextCursor() == reqCursor {
		return newInvalidArgument(
			ErrInvalidListCostEventsResponse,
			"next_cursor must not repeat request cursor %q",
			reqCursor,
		)
	}
	for i, ev := range events {
		if err := validateResponseCostEvent(i, ev, req); err != nil {
			return err
		}
		if i > 0 && CompareCostEvents(events[i-1], ev) > 0 {
			return newInvalidArgument(
				ErrInvalidListCostEventsResponse,
				"events[%d]: id %q violates chronological order (occurred_at ASC, id ASC)",
				i, ev.GetId(),
			)
		}
	}
	return checkDuplicateCostEventIDs(events)
}

func validateResponseCostEvent(i int, ev *pbc.CostEvent, req *pbc.ListCostEventsRequest) error {
	if ev == nil {
		return newInvalidArgument(ErrInvalidListCostEventsResponse, "events[%d]: event is nil", i)
	}
	if err := ValidateCostEvent(ev); err != nil {
		return invalidRecord(ErrInvalidListCostEventsResponse, "events", i, err)
	}
	if !CostEventMatchesFilter(ev, req) {
		return newInvalidArgument(
			ErrInvalidListCostEventsResponse,
			"events[%d]: event id %q does not match the requested filters",
			i, ev.GetId(),
		)
	}
	return nil
}

func checkDuplicateCostEventIDs(events []*pbc.CostEvent) error {
	if i, first, dup := findDuplicate(events, (*pbc.CostEvent).GetId); dup {
		return newInvalidArgument(
			ErrInvalidListCostEventsResponse,
			"events[%d]: duplicates id %q of events[%d]",
			i, events[i].GetId(), first,
		)
	}
	return nil
}

// CompareCostEvents compares two CostEvent records in canonical chronological
// order: occurred_at ascending (seconds, then nanoseconds), breaking ties by id
// ascending. It does not allocate.
func CompareCostEvents(a, b *pbc.CostEvent) int {
	aTS, bTS := a.GetOccurredAt(), b.GetOccurredAt()
	return cmp.Or(
		cmp.Compare(aTS.GetSeconds(), bTS.GetSeconds()),
		cmp.Compare(aTS.GetNanos(), bTS.GetNanos()),
		cmp.Compare(a.GetId(), b.GetId()),
	)
}

// SortCostEvents sorts events in-place in canonical chronological order
// (occurred_at ASC, id ASC).
func SortCostEvents(events []*pbc.CostEvent) {
	slices.SortFunc(events, CompareCostEvents)
}
