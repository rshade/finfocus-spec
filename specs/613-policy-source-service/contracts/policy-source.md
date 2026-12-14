# Contract: Policy Source Surface

## gRPC

`finfocus.v1.PolicySourceService/EvaluatePolicies(EvaluatePoliciesRequest) -> EvaluatePoliciesResponse`

## Go, `pluginsdk`

- `PolicySourceProvider` with `EvaluatePolicies(ctx, *pbc.EvaluatePoliciesRequest)`
- `ValidateEvaluatePoliciesRequest(req)`, `ValidateEvaluatePoliciesResponse(req, resp)`,
  `ValidatePolicyEvaluation(e)`
- `ErrInvalidEvaluatePoliciesRequest`, `ErrInvalidEvaluatePoliciesResponse`, `ErrInvalidPolicyEvaluation`

## Go, `sdk/go/testing`

- The same validators and sentinels, `PolicySourceErrorDomain`
- `MockPolicySource{Evaluations, Failures}`
- `PolicySourceServer`, `NewPolicySourceHarness`, `RunPolicySourceConformance`

## TypeScript

- `PolicySourceClient.evaluatePolicies(request)`, `POLICY_SOURCE_ERROR_DOMAIN`
