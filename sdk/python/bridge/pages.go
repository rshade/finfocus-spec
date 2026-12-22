package main

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// Use the original request so the Go SDK can bind opaque tokens to their filters.
func (c command) page(msg proto.Message) ([]byte, error) {
	var err error
	switch response := msg.(type) {
	case *pbc.ListCostEventsResponse:
		req := new(pbc.ListCostEventsRequest)
		if err = proto.Unmarshal(c.Request, req); err != nil {
			return nil, err
		}
		response.Events, response.NextCursor, err = pluginsdk.PaginateCostEvents(response.GetEvents(), req)
	case *pbc.GetLicenseEntitlementsResponse:
		req := new(pbc.GetLicenseEntitlementsRequest)
		if err = proto.Unmarshal(c.Request, req); err != nil {
			return nil, err
		}
		response.Entitlements, response.NextPageToken, response.TotalCount, err = pluginsdk.PaginateLicenseEntitlements(
			response.GetEntitlements(),
			req,
		)
	case *pbc.GetContractCommitmentsResponse:
		response.Commitments, response.NextPageToken, response.TotalCount, err = pluginsdk.PaginateContractCommitments(
			response.GetCommitments(),
			c.Limit,
			string(c.Request),
		)
	case *pbc.GetSkuPricesResponse:
		req := new(pbc.GetSkuPricesRequest)
		if err = proto.Unmarshal(c.Request, req); err != nil {
			return nil, err
		}
		response.SkuPrices, response.NextPageToken, response.TotalCount, err = pluginsdk.PaginateSkuPrices(
			response.GetSkuPrices(),
			req,
		)
	case *pbc.GetInvoiceDetailsResponse:
		response.InvoiceDetails, response.NextPageToken, response.TotalCount, err = pluginsdk.PaginateInvoiceDetails(
			response.GetInvoiceDetails(),
			c.Limit,
			string(c.Request),
		)
	case *pbc.GetBillingPeriodsResponse:
		response.BillingPeriods, response.NextPageToken, response.TotalCount, err = pluginsdk.PaginateBillingPeriods(
			response.GetBillingPeriods(),
			c.Limit,
			string(c.Request),
		)
	default:
		return nil, fmt.Errorf("unsupported pagination for %T", msg)
	}
	if err != nil {
		return nil, err
	}
	return proto.Marshal(msg)
}
