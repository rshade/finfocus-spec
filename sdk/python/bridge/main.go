// Package main runs Go SDK validators, conformance, and the plugin CLI for the Python SDK over a private pipe.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	pt "github.com/rshade/finfocus-spec/sdk/go/testing"
)

type command struct {
	Tokens []string `json:"Tokens"`
	Format string   `json:"Format"`

	Op       string            `json:"Op"`
	Type     string            `json:"Type"`
	Data     []byte            `json:"Data"`
	Request  []byte            `json:"Request"`
	Limit    int32             `json:"Limit"`
	Metadata map[string]string `json:"Metadata"`
}

// reply carries a failure's gRPC status when the rule gave one, so Python
// plugins refuse with the code and details a Go plugin would send.
type reply struct {
	Error  string     `json:"Error"`
	Code   codes.Code `json:"Code"`
	Status []byte     `json:"Status"`
	Value  any        `json:"Value"`
}

func main() {
	rules := newChecks()
	input := json.NewDecoder(os.Stdin)
	output := json.NewEncoder(os.Stdout)
	for {
		var cmd command
		if err := input.Decode(&cmd); err != nil {
			return
		}
		if cmd.Op == "cli" {
			os.Exit(runCLI(cmd.Data))
		}
		value, err := cmd.execute(rules)
		result := reply{Value: value}
		if err != nil {
			result.Error = err.Error()
			if st, ok := status.FromError(err); ok {
				result.Code = st.Code()
				result.Status, _ = proto.Marshal(st.Proto())
			}
		}
		if err = output.Encode(result); err != nil {
			return
		}
	}
}

func (c command) execute(rules checks) (any, error) {
	if c.Op == "certify" {
		return c.certify()
	}
	typ, err := protoregistry.GlobalTypes.FindMessageByName(protoreflect.FullName(c.Type))
	if err != nil {
		return nil, err
	}
	msg := typ.New().Interface()
	if err = proto.Unmarshal(c.Data, msg); err != nil {
		return nil, err
	}
	return c.message(msg, rules)
}

func (c command) message(msg proto.Message, rules checks) (any, error) {
	if c.Op == "validate" {
		return nil, c.validate(msg, rules)
	}
	return nil, fmt.Errorf("unsupported %s for %s", c.Op, c.Type)
}

type reportedPlugin struct {
	*pluginsdk.BasePlugin

	info *pbc.GetPluginInfoResponse
}

func (p reportedPlugin) GetPluginInfo(context.Context, *pbc.GetPluginInfoRequest) (*pbc.GetPluginInfoResponse, error) {
	if p.info == nil {
		return nil, errors.New("plugin info required")
	}
	return p.info, nil
}

func runCLI(data []byte) int {
	info := new(pbc.GetPluginInfoResponse)
	if err := proto.Unmarshal(data, info); err != nil {
		return 1
	}
	plugin := reportedPlugin{pluginsdk.NewBasePlugin(info.GetName()), info}
	return pluginsdk.Run(pluginsdk.ServeConfig{Plugin: plugin})
}

func withRequest[T proto.Message, R proto.Message](c command, req T, resp R, validate func(T, R) error) error {
	if c.Request == nil {
		return fmt.Errorf("original request required for %T", resp)
	}
	if err := proto.Unmarshal(c.Request, req); err != nil {
		return err
	}
	return validate(req, resp)
}
func (c command) validate(msg proto.Message, rules checks) error {
	if check := rules[msg.ProtoReflect().Descriptor().FullName()]; check != nil {
		return check(msg)
	}
	switch m := msg.(type) {
	case *pbc.GetPluginInfoResponse:
		info := pluginsdk.PluginInfo{Name: m.GetName(), Version: m.GetVersion(), SpecVersion: m.GetSpecVersion(),
			Providers: m.GetProviders(), Metadata: m.GetMetadata(), Capabilities: m.GetCapabilities(),
			Settings: m.GetSettings(), SupportedResources: m.GetSupportedResources(),
			SupportedLifecycle: m.GetSupportedLifecycle(), SupportedVulnerabilities: m.GetSupportedVulnerabilities()}
		return info.Validate()
	case *pbc.AllocateResponse:
		return withRequest(c, new(pbc.AllocateRequest), m, pluginsdk.ValidateAllocateResponse)
	case *pbc.EvaluatePoliciesResponse:
		return withRequest(c, new(pbc.EvaluatePoliciesRequest), m, pluginsdk.ValidateEvaluatePoliciesResponse)
	case *pbc.GetBillingPeriodsResponse:
		return withRequest(c, new(pbc.GetBillingPeriodsRequest), m, pluginsdk.ValidateGetBillingPeriodsResponse)
	case *pbc.GetContractCommitmentsResponse:
		return withRequest(
			c,
			new(pbc.GetContractCommitmentsRequest),
			m,
			pluginsdk.ValidateGetContractCommitmentsResponse,
		)
	case *pbc.GetInvoiceDetailsResponse:
		return withRequest(c, new(pbc.GetInvoiceDetailsRequest), m, pluginsdk.ValidateGetInvoiceDetailsResponse)
	case *pbc.GetLicenseEntitlementsResponse:
		return withRequest(
			c,
			new(pbc.GetLicenseEntitlementsRequest),
			m,
			pluginsdk.ValidateGetLicenseEntitlementsResponse,
		)
	case *pbc.GetSupportLifecyclesResponse:
		return withRequest(c, new(pbc.GetSupportLifecyclesRequest), m, pluginsdk.ValidateGetSupportLifecyclesResponse)
	case *pbc.GetVulnerabilitiesResponse:
		return withRequest(c, new(pbc.GetVulnerabilitiesRequest), m, pluginsdk.ValidateGetVulnerabilitiesResponse)
	case *pbc.ListCostEventsResponse:
		return withRequest(c, new(pbc.ListCostEventsRequest), m, pluginsdk.ValidateListCostEventsResponse)
	case *pbc.ParseResponse:
		return withRequest(c, new(pbc.ParseRequest), m, pluginsdk.ValidateParseResponse)
	case *pbc.ScoreRecommendationsResponse:
		return withRequest(c, new(pbc.ScoreRecommendationsRequest), m, pluginsdk.ValidateScoreRecommendationsResponse)
	case *pbc.ParseRequest:
		limits, err := pluginsdk.ParseParseLimits(c.Metadata)
		if err != nil {
			return err
		}
		return pluginsdk.ValidateParseRequest(m, limits)
	case *pbc.ScoreRecommendationsRequest:
		return pluginsdk.ValidateScoreRecommendationsRequest(m, c.Limit)
	case *pbc.ResolveResourceTypesRequest:
		if c.Limit == 0 {
			c.Limit = pluginsdk.DefaultMaxSourceTypes
		}
		return pluginsdk.ValidateResolveResourceTypesRequest(m, c.Limit)
	case *pbc.BatchCostRequest:
		_, err := pluginsdk.ValidateBatchCostRequest(m, c.Limit)
		return err
	}
	return fmt.Errorf("no standalone Go validator for %T", msg)
}

type checks map[protoreflect.FullName]func(proto.Message) error

func register[T proto.Message](table checks, fn func(T) error) {
	var zero T
	table[zero.ProtoReflect().Descriptor().FullName()] = func(msg proto.Message) error {
		typed, ok := msg.(T)
		if !ok {
			return fmt.Errorf("unexpected message type %T", msg)
		}
		return fn(typed)
	}
}

// Bind each validator to the protobuf type in its signature.
func newChecks() checks {
	table := make(checks)
	register(table, pluginsdk.ValidateActualCostImpact)
	register(table, pluginsdk.ValidateAllocateRequest)
	register(table, pt.ValidateBillingPeriod)
	register(table, pluginsdk.ValidateCarbonEmissionRecord)
	register(table, pluginsdk.ValidateContractCommitment)
	register(table, pluginsdk.ValidateCostEvent)
	register(table, pt.ValidateEstimateCostRequest)
	register(table, pluginsdk.ValidateEstimateCostResponse)
	register(table, pluginsdk.ValidateEvaluatePoliciesRequest)
	register(table, pluginsdk.ValidateFocusRecord)
	register(table, pluginsdk.ValidateActualCostRequest)
	register(table, pluginsdk.ValidateActualCostResponse)
	register(table, pluginsdk.ValidateGetBillingPeriodsRequest)
	register(table, pt.ValidateBudgetsResponse)
	register(table, pluginsdk.ValidateGetCarbonEmissionsRequest)
	register(table, pluginsdk.ValidateGetCarbonEmissionsResponse)
	register(table, pluginsdk.ValidateGetContractCommitmentsRequest)
	register(table, pluginsdk.ValidateGetInvoiceDetailsRequest)
	register(table, pluginsdk.ValidateGetLicenseEntitlementsRequest)
	register(table, pt.ValidateGetPricingSpecRequest)
	register(table, pt.ValidatePricingSpecResponse)
	register(table, pluginsdk.ValidateProjectedCostRequest)
	register(table, pluginsdk.ValidateGetProjectedCostResponse)
	register(table, pt.ValidateGetRecommendationsRequest)
	register(table, pt.ValidateGetStatsRequest)
	register(table, pt.ValidateStatsResponse)
	register(table, pluginsdk.ValidateGetSupportLifecyclesRequest)
	register(table, pluginsdk.ValidateGetVulnerabilitiesRequest)
	register(table, pt.ValidateInvoiceDetail)
	register(table, pluginsdk.ValidateLicenseEntitlement)
	register(table, pluginsdk.ValidateListCostEventsRequest)
	register(table, pluginsdk.ValidatePolicyEvaluation)
	register(table, pt.ValidatePricingSpec)
	register(table, pluginsdk.ValidateProductLookup)
	register(table, pluginsdk.ValidateRecommendation)
	register(table, pluginsdk.ValidateRecommendationFilter)
	register(table, pluginsdk.ValidateRecommendationImpact)
	register(table, pluginsdk.ValidateRecommendationSummary)
	register(table, pluginsdk.ValidateResourceDescriptor)
	register(table, pluginsdk.ValidateResourceRecommendationInfo)
	register(table, pluginsdk.ValidateSourceSupportLifecycle)
	register(table, pt.ValidateSupportsRequest)
	register(table, pluginsdk.ValidateSupportsResponse)
	register(table, pluginsdk.ValidateVulnerabilitySummary)
	return table
}
