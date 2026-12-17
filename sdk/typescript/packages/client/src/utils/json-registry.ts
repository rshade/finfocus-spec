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

import { createRegistry } from "@bufbuild/protobuf";
import { PolicyEvaluationSchema } from "../generated/finfocus/v1/policy_source_pb.js";

/**
 * Message types that finfocus.v1 packs into google.protobuf.Any fields.
 * Proto3 JSON cannot write or read an Any whose type is not registered, so
 * pass this as `registry` to toJson and fromJson, or as
 * `jsonOptions: { registry: finfocusJsonRegistry }` to a JSON transport you
 * build yourself. The default CostSourceClient and RecommendationScorerClient
 * transports already use it. The binary format needs no registry.
 */
export const finfocusJsonRegistry = createRegistry(PolicyEvaluationSchema);
