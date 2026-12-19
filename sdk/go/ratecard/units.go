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

package ratecard

// Standard unit names. A plugin lists the ones it supports in its Vocabulary and may add its own.
// GB is 10^9 bytes and GiB is 2^30 bytes.
const (
	UnitInstanceHour     = "instance-hour"
	UnitGPUHour          = "gpu-hour"
	UnitVCPUHour         = "vcpu-hour"
	UnitGiBHour          = "gib-hour"
	UnitGiBMonth         = "gib-month"
	UnitGBMonth          = "gb-month"
	UnitGiB              = "gib"
	UnitIPHour           = "ip-hour"
	UnitIPMonth          = "ip-month"
	UnitThousandRequests = "thousand-requests"
)

// StandardUnits returns a new list of every standard unit name.
func StandardUnits() []string {
	return []string{
		UnitInstanceHour, UnitGPUHour, UnitVCPUHour, UnitGiBHour, UnitGiBMonth,
		UnitGBMonth, UnitGiB, UnitIPHour, UnitIPMonth, UnitThousandRequests,
	}
}
