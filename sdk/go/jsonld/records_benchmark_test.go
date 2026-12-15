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
	"testing"

	"github.com/rshade/finfocus-spec/sdk/go/jsonld"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func BenchmarkSerializeCarbonEmission(b *testing.B) {
	serializer := jsonld.NewSerializer()
	record := &pbc.CarbonEmissionRecord{
		Id: "row-1", Provider: "example", AccountId: "acct", Region: "us-east-1",
		Service: "compute", Value: f64p(12.5), Unit: "gCO2e",
		Method: pbc.CarbonAccountingMethod_CARBON_ACCOUNTING_METHOD_MARKET_BASED,
		Scope:  pbc.CarbonEmissionsScope_CARBON_EMISSIONS_SCOPE_SCOPE_2,
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := serializer.SerializeCarbonEmission(record); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSerializeRecommendation(b *testing.B) {
	serializer := jsonld.NewSerializer()
	record := sampleRecommendation()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := serializer.SerializeRecommendation(record); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSerializeAllocationRow(b *testing.B) {
	serializer := jsonld.NewSerializer()
	row := &pbc.AllocationRow{
		Subject: map[string]string{"kind": "workload", "namespace": "payments"},
		CpuCost: 1, MemCost: 2, TotalCost: 3, Currency: "USD",
		AllocatedMethodId: "cpu-share", AllocatedResourceId: "node-a",
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := serializer.SerializeAllocationRow(row); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWriteCarbonEmissionNDJSON_32(b *testing.B) {
	serializer := jsonld.NewSerializer()
	records := make([]*pbc.CarbonEmissionRecord, 32)
	for i := range records {
		records[i] = &pbc.CarbonEmissionRecord{
			Id: "row", Provider: "example", Value: f64p(float64(i)), Unit: "gCO2e",
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		var buf bytes.Buffer
		if _, err := serializer.WriteCarbonEmissionNDJSON(context.Background(), records, &buf); err != nil {
			b.Fatal(err)
		}
	}
}
