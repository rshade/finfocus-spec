// Package main runs the same validators and serializers as Go plugins over private pipes.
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

	"github.com/rshade/finfocus-spec/sdk/go/currency"
	"github.com/rshade/finfocus-spec/sdk/go/jsonld"
	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	"github.com/rshade/finfocus-spec/sdk/go/pricing"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/registry"
	pt "github.com/rshade/finfocus-spec/sdk/go/testing"
)

type command struct {
	Tokens  []string         `json:"Tokens"`
	Format  string           `json:"Format"`
	Profile pbc.UsageProfile `json:"Profile"`

	Op           string            `json:"Op"`
	Type         string            `json:"Type"`
	Data         []byte            `json:"Data"`
	Request      []byte            `json:"Request"`
	Limit        int32             `json:"Limit"`
	Metadata     map[string]string `json:"Metadata"`
	Lenient      bool              `json:"Lenient"`
	RawPersonal  bool              `json:"RawPersonal"`
	RawRequester bool              `json:"RawRequester"`
	Base         float64           `json:"Base"`
	Rate         *float64          `json:"Rate"`
	Growth       pbc.GrowthType    `json:"Growth"`
	Periods      int               `json:"Periods"`
}
type mergeResult struct {
	Lifecycle []byte `json:"Lifecycle"`
	Skipped   bool   `json:"Skipped"`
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
	switch c.Op {
	case "certify":
		return c.certify()
	case "plan_change":
		return pluginsdk.MapPlanChange(c.Format, c.Tokens)
	case "monthly_hours":
		return pluginsdk.DefaultMonthlyHours(c.Profile), nil
	case "manifest":
		return nil, registry.ValidatePluginManifest(c.Data)
	case "plugin_name":
		return nil, registry.ValidatePluginName(string(c.Data))
	case "currency":
		return currency.GetCurrency(string(c.Data))
	case "currencies":
		return currency.AllCurrencies(), nil
	case "providers":
		return pricing.GetAllProviders(), nil
	case "billing_modes":
		return pricing.GetAllBillingModes(), nil
	case "growth":
		cost, _, err := pricing.ProjectCostSafely(c.Base, c.Growth, c.Rate, c.Periods)
		return cost, err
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
	switch c.Op {
	case "validate":
		return nil, c.validate(msg, rules)
	case "jsonld":
		return c.serialize(msg)
	case "page":
		return c.page(msg)
	case "advertises":
		if info, ok := msg.(*pbc.GetPluginInfoResponse); ok {
			m := c.Metadata
			return pluginsdk.AdvertisesResource(
				info,
				m["provider"],
				m["resource_type"],
				m["region"],
				m["billing_mode"],
			), nil
		}
	case "focus_errors":
		if record, ok := msg.(*pbc.FocusCostRecord); ok {
			problems := pluginsdk.ValidateFocusRecordWithOptions(
				record,
				pluginsdk.ValidationOptions{Mode: pluginsdk.ValidationModeAggregate},
			)
			out := make([]string, 0, len(problems))
			for _, problem := range problems {
				out = append(out, problem.Error())
			}
			return out, nil
		}
	case "summary":
		if resp, ok := msg.(*pbc.GetRecommendationsResponse); ok {
			return proto.Marshal(pluginsdk.CalculateRecommendationSummary(resp.GetRecommendations(), string(c.Request)))
		}
	case "merge":
		if plugin, ok := msg.(*pbc.SupportLifecycle); ok {
			source := new(pbc.SupportLifecycle)
			if err := proto.Unmarshal(c.Request, source); err != nil {
				return nil, err
			}
			merged, skipped := pluginsdk.MergeSupportLifecycle(plugin, source)
			data, err := proto.Marshal(merged)
			return mergeResult{Lifecycle: data, Skipped: skipped}, err
		}
	}
	return nil, fmt.Errorf("unsupported %s for %s", c.Op, c.Type)
}

func (c command) serialize(msg proto.Message) ([]byte, error) {
	s := jsonld.NewSerializer(
		jsonld.WithRawPersonalFields(c.RawPersonal),
		jsonld.WithRawRequesterDetails(c.RawRequester),
	)
	switch m := msg.(type) {
	case *pbc.FocusCostRecord:
		return s.Serialize(m)
	case *pbc.ContractCommitment:
		return s.SerializeCommitment(m)
	case *pbc.BillingPeriod:
		return s.SerializeBillingPeriod(m)
	case *pbc.InvoiceDetail:
		return s.SerializeInvoiceDetail(m)
	case *pbc.AllocationRow:
		return s.SerializeAllocationRow(m)
	case *pbc.CarbonEmissionRecord:
		return s.SerializeCarbonEmission(m)
	case *pbc.Recommendation:
		return s.SerializeRecommendation(m)
	}
	return nil, fmt.Errorf("unsupported JSON-LD record %T", msg)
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
	if c.Lenient {
		req, ok := msg.(*pbc.GetProjectedCostRequest)
		if !ok {
			return fmt.Errorf("no lenient Go validator for %T", msg)
		}
		return pluginsdk.ValidateProjectedCostRequestLenient(req)
	}
	if check := rules[msg.ProtoReflect().Descriptor().FullName()]; check != nil {
		return check(msg)
	}
	return c.validateWithContext(msg)
}

func (c command) validateWithContext(msg proto.Message) error {
	switch m := msg.(type) {
	case *pbc.GetPluginInfoResponse:
		info := pluginsdk.PluginInfo{Name: m.GetName(), Version: m.GetVersion(), SpecVersion: m.GetSpecVersion(),
			Providers: m.GetProviders(), Metadata: m.GetMetadata(), Capabilities: m.GetCapabilities(),
			Settings: m.GetSettings(), SupportedResources: m.GetSupportedResources(),
			SupportedLifecycle: m.GetSupportedLifecycle(), SupportedVulnerabilities: m.GetSupportedVulnerabilities()}
		return info.Validate()
	case *pbc.AllocateResponse:
		return withRequest(c, new(pbc.AllocateRequest), m, pluginsdk.ValidateAllocateResponse)
	case *pbc.GetScopedCostResponse:
		return withRequest(c, new(pbc.GetScopedCostRequest), m, pluginsdk.ValidateGetScopedCostResponse)
	case *pbc.ResolveOwnershipResponse:
		return withRequest(c, new(pbc.ResolveOwnershipRequest), m, pluginsdk.ValidateResolveOwnershipResponse)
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
	case *pbc.GetSkuPricesResponse:
		return withRequest(c, new(pbc.GetSkuPricesRequest), m, pluginsdk.ValidateGetSkuPricesResponse)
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
	registerSourceChecks(table)
	register(table, pluginsdk.ValidateActualCostRequest)
	register(table, pluginsdk.ValidateActualCostResponse)
	register(table, pluginsdk.ValidateGetBillingPeriodsRequest)
	register(table, pt.ValidateBudgetsResponse)
	register(table, pluginsdk.ValidateGetCarbonEmissionsRequest)
	register(table, pluginsdk.ValidateGetCarbonEmissionsResponse)
	register(table, pluginsdk.ValidateGetContractCommitmentsRequest)
	register(table, pluginsdk.ValidateGetInvoiceDetailsRequest)
	register(table, pluginsdk.ValidateGetSkuPricesRequest)
	register(table, pluginsdk.ValidateSkuPrice)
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

func registerSourceChecks(table checks) {
	register(table, pluginsdk.ValidateResolveOwnershipRequest)
	register(table, pluginsdk.ValidateOwnershipRecord)
	register(table, pluginsdk.ValidateGetUnitMetricsRequest)
	register(table, pluginsdk.ValidateGetUnitMetricsResponse)
	register(table, pluginsdk.ValidateUnitMetricRow)
	register(table, pluginsdk.ValidateGetScopedCostRequest)
	register(table, pluginsdk.ValidateScopedCostRow)
}
