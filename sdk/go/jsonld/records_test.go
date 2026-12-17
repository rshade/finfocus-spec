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

package jsonld_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/rshade/finfocus-spec/sdk/go/jsonld"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func f64p(v float64) *float64 { return &v }

func sha256Prefix(value string) string {
	sum := sha256.Sum256([]byte(value))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func TestSerializeCarbonEmission_ExplicitZeroAndNoCostLink(t *testing.T) {
	t.Parallel()
	start := timestamppb.New(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	end := timestamppb.New(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC))
	record := &pbc.CarbonEmissionRecord{
		Id:        "row-1",
		Provider:  "example",
		AccountId: "acct-1",
		Region:    "us-east-1",
		Service:   "compute",
		Start:     start,
		End:       end,
		Method:    pbc.CarbonAccountingMethod_CARBON_ACCOUNTING_METHOD_MARKET_BASED,
		Scope:     pbc.CarbonEmissionsScope_CARBON_EMISSIONS_SCOPE_SCOPE_2,
		Value:     f64p(0),
		Unit:      "gCO2e",
	}
	doc := mustCarbon(t, jsonld.NewSerializer(), record)
	if doc["@type"] != jsonld.CarbonEmissionRecordType {
		t.Fatalf("type = %v", doc["@type"])
	}
	if doc["@id"] != "urn:focus:carbon:row-1" {
		t.Fatalf("id = %v", doc["@id"])
	}
	emissions, ok := doc["emissions"].(map[string]any)
	if !ok {
		t.Fatalf("emissions = %#v", doc["emissions"])
	}
	if emissions["@type"] != "schema:QuantitativeValue" || emissions["value"] != 0.0 ||
		emissions["unitText"] != "gCO2e" {
		t.Fatalf("emissions = %#v", emissions)
	}
	for _, forbidden := range []string{"billedCost", "resourceId", "billingAccountId"} {
		if _, present := doc[forbidden]; present {
			t.Fatalf("carbon document contains %s", forbidden)
		}
	}
}

func TestSerializeCarbonEmission_NilValueOmitsEmissions(t *testing.T) {
	t.Parallel()
	doc := mustCarbon(t, jsonld.NewSerializer(), &pbc.CarbonEmissionRecord{Id: "row-2", Provider: "example"})
	if _, present := doc["emissions"]; present {
		t.Fatal("nil value was written as emissions")
	}
}

func TestSerializeCarbonEmission_EmptyIDIgnoresModelRevision(t *testing.T) {
	t.Parallel()
	base := &pbc.CarbonEmissionRecord{
		Provider:  "example",
		Source:    "inventory",
		AccountId: "acct-1",
		Region:    "us-east-1",
		Service:   "compute",
		Method:    pbc.CarbonAccountingMethod_CARBON_ACCOUNTING_METHOD_LOCATION_BASED,
		Scope:     pbc.CarbonEmissionsScope_CARBON_EMISSIONS_SCOPE_TOTAL,
		Value:     f64p(10),
		Unit:      "gCO2e",
	}
	revised := &pbc.CarbonEmissionRecord{
		Provider:     base.GetProvider(),
		Source:       base.GetSource(),
		AccountId:    base.GetAccountId(),
		Region:       base.GetRegion(),
		Service:      base.GetService(),
		Method:       base.GetMethod(),
		Scope:        base.GetScope(),
		ModelVersion: "v2",
		Value:        f64p(12),
		Unit:         "gCO2e",
	}
	serializer := jsonld.NewSerializer()
	first := mustCarbon(t, serializer, base)
	second := mustCarbon(t, serializer, revised)
	if first["@id"] == "" || first["@id"] != second["@id"] {
		t.Fatalf("ids = %v and %v", first["@id"], second["@id"])
	}
	other := mustCarbon(t, serializer, &pbc.CarbonEmissionRecord{Provider: "other", AccountId: "acct-1"})
	if other["@id"] == first["@id"] {
		t.Fatal("different inventory rows shared an id")
	}
}

func TestSerializeCarbonEmission_RejectsNilUTF8AndNaN(t *testing.T) {
	t.Parallel()
	serializer := jsonld.NewSerializer()
	if _, err := serializer.SerializeCarbonEmission(nil); err == nil {
		t.Fatal("nil record succeeded")
	}
	if _, err := serializer.SerializeCarbonEmission(&pbc.CarbonEmissionRecord{Id: "bad\xff"}); err == nil {
		t.Fatal("invalid UTF-8 succeeded")
	}
	if _, err := serializer.SerializeCarbonEmission(&pbc.CarbonEmissionRecord{
		Id: "row", Value: f64p(math.NaN()), Unit: "gCO2e",
	}); err == nil {
		t.Fatal("NaN emissions succeeded")
	}
}

func TestSerializeRecommendation_PrivacyDeltaAndOverspend(t *testing.T) {
	t.Parallel()
	record := sampleRecommendation()
	doc := mustRecommendation(t, jsonld.NewSerializer(), record)
	if doc["@id"] != "urn:focus:recommendation:rec-1" {
		t.Fatalf("id = %v", doc["@id"])
	}
	if doc["description"] != sha256Prefix("alice@example.test owns this") {
		t.Fatalf("description = %v", doc["description"])
	}
	action, ok := doc["action"].(map[string]any)
	if !ok || action["@type"] != jsonld.AnomalyActionType {
		t.Fatalf("action = %#v", doc["action"])
	}
	dimensions, ok := action["dimensions"].(map[string]any)
	if !ok || dimensions["account"] != sha256Prefix("acct-9") {
		t.Fatalf("dimensions = %#v", action["dimensions"])
	}
	if action["anomalyType"] != "cost spike" {
		t.Fatalf("anomaly type = %v", action["anomalyType"])
	}
	impact, ok := doc["impact"].(map[string]any)
	if !ok {
		t.Fatal("missing impact")
	}
	savings, ok := impact["estimatedSavings"].(map[string]any)
	if !ok || savings["value"] != -12.5 || savings["currency"] != "USD" {
		t.Fatalf("savings = %#v", impact["estimatedSavings"])
	}
	deltas, ok := impact["impactMetricDeltas"].([]any)
	if !ok || len(deltas) != 1 {
		t.Fatalf("deltas = %#v", impact["impactMetricDeltas"])
	}
	delta, ok := deltas[0].(map[string]any)
	if !ok || delta["value"] != -20.0 || delta["unitText"] != "gCO2e" {
		t.Fatalf("delta = %#v", deltas[0])
	}
	if _, present := delta["kind"]; !present {
		t.Fatal("delta missing kind")
	}
}

func TestSerializeRecommendation_RawPersonalFieldsDoNotRevealRequesterDetails(t *testing.T) {
	t.Parallel()
	serializer := jsonld.NewSerializer(jsonld.WithRawPersonalFields(true))
	doc := mustRecommendation(t, serializer, sampleRecommendation())
	if doc["description"] != "alice@example.test owns this" {
		t.Fatalf("description = %v", doc["description"])
	}
	cost := focus15Record(focus15RequesterDetails)
	cost.Tags = map[string]string{"owner": "team"}
	raw, err := serializer.Serialize(cost)
	if err != nil {
		t.Fatal(err)
	}
	costDoc := decodeJSONLD(t, raw)
	if _, present := costDoc["requesterDetails"]; present {
		t.Fatal("personal-field opt-in wrote requester details")
	}
	if _, present := costDoc["requesterDetailsHash"]; !present {
		t.Fatal("requester details hash missing")
	}
	if tags, ok := costDoc["tags"].(map[string]any); !ok || tags["owner"] != "team" {
		t.Fatalf("cost tags = %#v", costDoc["tags"])
	}
}

func TestSerializeRecommendation_OneSidedMetricHasNoDelta(t *testing.T) {
	t.Parallel()
	record := sampleRecommendation()
	record.Impact.ProjectedImpactMetrics = []*pbc.ImpactMetric{
		{
			Kind:  pbc.MetricKind_METRIC_KIND_ENERGY_CONSUMPTION,
			Value: 3,
			Unit:  "kWh",
		},
	}
	doc := mustRecommendation(t, jsonld.NewSerializer(), record)
	impact, ok := doc["impact"].(map[string]any)
	if !ok {
		t.Fatal("missing impact")
	}
	if _, present := impact["impactMetricDeltas"]; present {
		t.Fatalf("one-sided metrics produced a delta: %#v", impact["impactMetricDeltas"])
	}
	current, ok := impact["currentImpactMetrics"].([]any)
	if !ok || len(current) != 2 {
		t.Fatalf("current = %#v", impact["currentImpactMetrics"])
	}
}

func TestSerializeRecommendation_UnitMismatchHasNoDelta(t *testing.T) {
	t.Parallel()
	record := sampleRecommendation()
	record.Impact.CurrentImpactMetrics = []*pbc.ImpactMetric{
		{Kind: pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, Value: 100, Unit: "gCO2e"},
	}
	record.Impact.ProjectedImpactMetrics = []*pbc.ImpactMetric{
		{Kind: pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, Value: 1, Unit: "kg"},
	}
	doc := mustRecommendation(t, jsonld.NewSerializer(), record)
	impact, ok := doc["impact"].(map[string]any)
	if !ok {
		t.Fatal("missing impact")
	}
	if _, present := impact["impactMetricDeltas"]; present {
		t.Fatalf("unit mismatch produced a delta: %#v", impact["impactMetricDeltas"])
	}
}

func TestSerializeAllocationRow_ZeroCostNoteAndStableID(t *testing.T) {
	t.Parallel()
	row := &pbc.AllocationRow{
		Subject:             map[string]string{"kind": "__idle__", "node": "node-a", "namespace": "payments"},
		CpuCost:             0,
		MemCost:             0,
		TotalCost:           0,
		Currency:            "USD",
		Note:                "owned by ada@example.test",
		AllocatedMethodId:   "cpu-share",
		AllocatedResourceId: "node-a",
	}
	serializer := jsonld.NewSerializer()
	doc := mustAllocation(t, serializer, row)
	if doc["@type"] != jsonld.AllocationRowType {
		t.Fatalf("type = %v", doc["@type"])
	}
	subject, ok := doc["subject"].(map[string]any)
	if !ok || subject["kind"] != "__idle__" || subject["namespace"] != "payments" {
		t.Fatalf("subject = %#v", doc["subject"])
	}
	total, ok := doc["totalCost"].(map[string]any)
	if !ok || total["@type"] != "schema:MonetaryAmount" || total["value"] != 0.0 {
		t.Fatalf("totalCost = %#v", doc["totalCost"])
	}
	if doc["note"] != sha256Prefix(row.GetNote()) {
		t.Fatalf("note = %v", doc["note"])
	}
	row.TotalCost = 4
	revised := mustAllocation(t, serializer, row)
	if revised["@id"] != doc["@id"] {
		t.Fatalf("id changed from %v to %v", doc["@id"], revised["@id"])
	}
	raw := mustAllocation(t, jsonld.NewSerializer(jsonld.WithRawPersonalFields(true)), row)
	if raw["note"] != "owned by ada@example.test" {
		t.Fatalf("raw note = %v", raw["note"])
	}
}

func TestAllocationSubjectHash_PreservesOrdinaryIDsAndEscapesSeparators(t *testing.T) {
	t.Parallel()
	serializer := jsonld.NewSerializer()
	row := func(subject map[string]string) *pbc.AllocationRow {
		return &pbc.AllocationRow{
			Subject:             subject,
			Currency:            "USD",
			AllocatedMethodId:   "cpu",
			AllocatedResourceId: "node-a",
		}
	}
	idOf := func(t *testing.T, subject map[string]string) string {
		t.Helper()
		doc := mustAllocation(t, serializer, row(subject))
		id, ok := doc["@id"].(string)
		if !ok {
			t.Fatalf("id = %#v", doc["@id"])
		}
		return id
	}

	ordinary := map[string]string{"id": "pod-1", "kind": "workload", "resource": "cluster/ns:pod-1"}
	got := idOf(t, ordinary)
	want := allocationDocumentID("id=pod-1\nkind=workload\nresource=cluster/ns:pod-1\n", "USD", "cpu", "node-a")
	if got != want {
		t.Fatalf("ordinary id = %s, want %s", got, want)
	}

	pairs := []struct {
		name        string
		left, right map[string]string
	}{
		{
			name:  "newline value versus a second key",
			left:  map[string]string{"a": "b\nc=d"},
			right: map[string]string{"a": "b", "c": "d"},
		},
		{
			name:  "equals in the key versus the value",
			left:  map[string]string{"a=b": "c"},
			right: map[string]string{"a": "b=c"},
		},
		{
			name:  "backslash-equals versus an equals sign",
			left:  map[string]string{"a": `b\=c`},
			right: map[string]string{"a": "b=c"},
		},
	}
	for _, tt := range pairs {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if idOf(t, tt.left) == idOf(t, tt.right) {
				t.Fatal("subject components collided")
			}
		})
	}
}

func allocationDocumentID(subject, currency, method, resource string) string {
	var b strings.Builder
	for _, part := range []string{subject, currency, method, resource} {
		b.WriteString(strconv.Itoa(len(part)))
		b.WriteByte(':')
		b.WriteString(part)
		b.WriteByte('|')
	}
	sum := sha256.Sum256([]byte(b.String()))
	return "urn:focus:allocation:" + hex.EncodeToString(sum[:])
}

func TestSerializeAllocationRow_MethodDetailsArePersonal(t *testing.T) {
	t.Parallel()
	const details = "split for ada@example.test"
	row := &pbc.AllocationRow{
		Subject:                map[string]string{"kind": "workload"},
		Currency:               "USD",
		AllocatedMethodId:      "cpu-share",
		AllocatedMethodDetails: details,
	}
	raw, err := jsonld.NewSerializer().SerializeAllocationRow(row)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), details) {
		t.Fatal("allocated method details were written in the clear")
	}
	doc := decodeJSONLD(t, raw)
	if doc["allocatedMethodDetails"] != sha256Prefix(details) {
		t.Fatalf("allocatedMethodDetails = %v", doc["allocatedMethodDetails"])
	}
	if doc["allocatedMethodId"] != "cpu-share" {
		t.Fatalf("method id = %v", doc["allocatedMethodId"])
	}
	opened := mustAllocation(t, jsonld.NewSerializer(jsonld.WithRawPersonalFields(true)), row)
	if opened["allocatedMethodDetails"] != details {
		t.Fatalf("raw method details = %v", opened["allocatedMethodDetails"])
	}
}

func TestSerializeRecommendation_TypedNilActionDoesNotPanic(t *testing.T) {
	t.Parallel()
	serializer := jsonld.NewSerializer()
	setters := []func(*pbc.Recommendation){
		func(r *pbc.Recommendation) { r.ActionDetail = (*pbc.Recommendation_Rightsize)(nil) },
		func(r *pbc.Recommendation) { r.ActionDetail = (*pbc.Recommendation_Terminate)(nil) },
		func(r *pbc.Recommendation) { r.ActionDetail = (*pbc.Recommendation_Commitment)(nil) },
		func(r *pbc.Recommendation) { r.ActionDetail = (*pbc.Recommendation_Kubernetes)(nil) },
		func(r *pbc.Recommendation) { r.ActionDetail = (*pbc.Recommendation_Modify)(nil) },
		func(r *pbc.Recommendation) { r.ActionDetail = (*pbc.Recommendation_Anomaly)(nil) },
	}
	for _, set := range setters {
		record := sampleRecommendation()
		set(record)
		if _, err := serializer.SerializeRecommendation(record); err == nil {
			t.Fatal("typed nil action was accepted")
		}
	}
}

func TestSerializeRecommendation_TerminationReasonIsPersonal(t *testing.T) {
	t.Parallel()
	const reason = "idle box for ada@example.test"
	record := sampleRecommendation()
	record.ActionDetail = &pbc.Recommendation_Terminate{Terminate: &pbc.TerminateAction{
		TerminationReason: reason,
		IdleDays:          4,
	}}
	raw, err := jsonld.NewSerializer().SerializeRecommendation(record)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), reason) {
		t.Fatal("termination reason was written in the clear")
	}
	doc := decodeJSONLD(t, raw)
	action, ok := doc["action"].(map[string]any)
	if !ok || action["terminationReason"] != sha256Prefix(reason) {
		t.Fatalf("action = %#v", doc["action"])
	}
	if action["idleDays"] != 4.0 {
		t.Fatalf("idleDays = %#v", action["idleDays"])
	}
	opened := mustRecommendation(t, jsonld.NewSerializer(jsonld.WithRawPersonalFields(true)), record)
	openedAction, ok := opened["action"].(map[string]any)
	if !ok || openedAction["terminationReason"] != reason {
		t.Fatalf("raw action = %#v", opened["action"])
	}
}

func TestNDJSON_LinesLimitsAndCancellation(t *testing.T) {
	t.Parallel()
	records := []*pbc.CarbonEmissionRecord{
		{Id: "a", Provider: "example", Value: f64p(1), Unit: "gCO2e"},
		nil,
		{Id: "b", Provider: "example", Value: f64p(2), Unit: "gCO2e"},
	}
	serializer := jsonld.NewSerializer(jsonld.WithPrettyPrint(true))
	var buf bytes.Buffer
	result, err := serializer.WriteCarbonEmissionNDJSON(context.Background(), records, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if result.RecordsWritten != 2 || !result.HasErrors() {
		t.Fatalf("result = %+v", result)
	}
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %d (%q)", len(lines), buf.String())
	}
	for _, line := range lines {
		if strings.Contains(line, "\n") || !strings.Contains(line, `"@type"`) {
			t.Fatalf("line = %q", line)
		}
	}

	limited := jsonld.NewSerializer(jsonld.WithStreamLimits(jsonld.StreamLimits{MaxRecords: 1}))
	buf.Reset()
	_, err = limited.WriteCarbonEmissionNDJSON(context.Background(), records[:1], &buf)
	if err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	two := []*pbc.CarbonEmissionRecord{records[0], records[2]}
	_, err = limited.WriteCarbonEmissionNDJSON(context.Background(), two, &buf)
	if !errors.Is(err, jsonld.ErrMaxRecordsExceeded) {
		t.Fatalf("max records error = %v", err)
	}

	tiny := jsonld.NewSerializer(jsonld.WithStreamLimits(jsonld.StreamLimits{MaxRecordSize: 8}))
	buf.Reset()
	result, err = tiny.WriteCarbonEmissionNDJSON(context.Background(), records[:1], &buf)
	if err != nil || result.RecordsWritten != 0 || !errors.Is(result.Errors[0].Err, jsonld.ErrRecordTooLarge) {
		t.Fatalf("result=%+v err=%v", result, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	buf.Reset()
	_, err = serializer.StreamCarbonEmissionNDJSON(ctx, make(chan *pbc.CarbonEmissionRecord), &buf)
	if !errors.Is(err, context.Canceled) || buf.Len() != 0 {
		t.Fatalf("cancel err=%v bytes=%d", err, buf.Len())
	}

	buf.Reset()
	empty, err := serializer.WriteRecommendationNDJSON(context.Background(), nil, &buf)
	if err != nil || empty.RecordsWritten != 0 || buf.Len() != 0 {
		t.Fatalf("empty result=%+v err=%v", empty, err)
	}

	var partial partialWriter
	_, err = serializer.WriteAllocationRowNDJSON(context.Background(), []*pbc.AllocationRow{
		{Currency: "USD", Subject: map[string]string{"kind": "workload"}},
	}, &partial)
	if err == nil || !partial.resultCorrupted(t) {
		t.Fatalf("partial write err=%v", err)
	}
}

type partialWriter struct{ buf bytes.Buffer }

func (w *partialWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	_, _ = w.buf.Write(p[:1])
	return 1, io.ErrShortWrite
}

func (w *partialWriter) resultCorrupted(t *testing.T) bool {
	t.Helper()
	result := &jsonld.StreamResult{CorruptedOnCancel: true}
	return result.ValidateOutputNDJSON(w.buf.Bytes()) != nil
}

func sampleRecommendation() *pbc.Recommendation {
	return &pbc.Recommendation{
		Id:          "rec-1",
		Category:    pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY,
		ActionType:  pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_INVESTIGATE,
		Description: "alice@example.test owns this",
		Reasoning:   []string{"spike"},
		Source:      "example",
		Resource: &pbc.ResourceRecommendationInfo{
			Id:       "res-1",
			Name:     "api",
			Provider: "example",
			Tags:     map[string]string{"owner": "ada"},
		},
		ActionDetail: &pbc.Recommendation_Anomaly{Anomaly: &pbc.AnomalyAction{
			AnomalyType:  "cost spike",
			Metric:       "BilledCost",
			Dimensions:   map[string]string{"account": "acct-9"},
			ExpectedCost: f64p(10),
			ObservedCost: f64p(22.5),
		}},
		Impact: &pbc.RecommendationImpact{
			EstimatedSavings: -12.5,
			Currency:         "USD",
			CurrentCost:      22.5,
			ProjectedCost:    10,
			CurrentImpactMetrics: []*pbc.ImpactMetric{
				{
					Kind:       pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT,
					Value:      100,
					Unit:       "gCO2e",
					Provenance: pbc.CostProvenance_COST_PROVENANCE_BILLED,
				},
				{Kind: pbc.MetricKind_METRIC_KIND_WATER_USAGE, Value: 2, Unit: "L"},
			},
			ProjectedImpactMetrics: []*pbc.ImpactMetric{
				{Kind: pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, Value: 80, Unit: "gCO2e"},
				{
					Kind:  pbc.MetricKind_METRIC_KIND_ENERGY_CONSUMPTION,
					Value: 3,
					Unit:  "other",
				},
			},
		},
	}
}

func mustCarbon(t *testing.T, serializer *jsonld.Serializer, record *pbc.CarbonEmissionRecord) map[string]any {
	t.Helper()
	raw, err := serializer.SerializeCarbonEmission(record)
	if err != nil {
		t.Fatalf("serialize carbon: %v", err)
	}
	return decodeJSONLD(t, raw)
}

func mustRecommendation(t *testing.T, serializer *jsonld.Serializer, record *pbc.Recommendation) map[string]any {
	t.Helper()
	raw, err := serializer.SerializeRecommendation(record)
	if err != nil {
		t.Fatalf("serialize recommendation: %v", err)
	}
	return decodeJSONLD(t, raw)
}

func mustAllocation(t *testing.T, serializer *jsonld.Serializer, record *pbc.AllocationRow) map[string]any {
	t.Helper()
	raw, err := serializer.SerializeAllocationRow(record)
	if err != nil {
		t.Fatalf("serialize allocation: %v", err)
	}
	return decodeJSONLD(t, raw)
}
