import { create, clone } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { FocusCostRecord, FocusCostRecordSchema } from "../generated/finfocus/v1/focus_pb.js";
import { ValidationError } from "../errors/validation-error.js";
import { formatContractApplied, type ContractAppliedElement } from "./contract-commitment.js";

export class FocusRecordBuilder {
  private record: FocusCostRecord;

  constructor() {
    this.record = create(FocusCostRecordSchema);
  }

  withBilledCost(amount: number, currencyCode: string): this {
    if (!currencyCode || currencyCode.trim() === '') {
      throw new ValidationError("Currency code cannot be empty", "currencyCode");
    }
    this.record.billedCost = amount;
    this.record.billingCurrency = currencyCode;
    return this;
  }

  withBillingPeriod(start: Date, end: Date): this {
    if (end < start) {
      throw new ValidationError("Billing period end cannot be before start", "billingPeriod");
    }
    this.record.billingPeriodStart = timestampFromDate(start);
    this.record.billingPeriodEnd = timestampFromDate(end);
    return this;
  }

  withResourceId(id: string): this {
    if (!id || id.trim() === '') {
      throw new ValidationError("Resource ID cannot be empty", "resourceId");
    }
    this.record.resourceId = id;
    return this;
  }

  withProvider(provider: string): this {
    if (!provider || provider.trim() === '') {
      throw new ValidationError("Provider cannot be empty", "provider");
    }
    this.record.providerName = provider;
    return this;
  }

  /**
   * Sets the FOCUS 1.4 InvoiceDetailId: the invoice line item this cost row
   * contributes to. It is unique within an InvoiceId, so set invoiceId as well.
   */
  withInvoiceDetailId(id: string): this {
    if (!id || id.trim() === '') {
      throw new ValidationError("Invoice detail ID cannot be empty", "invoiceDetailId");
    }
    this.record.invoiceDetailId = id;
    return this;
  }

  /**
   * Stores a FOCUS ContractApplied JSON object. Use formatContractApplied to build one.
   * A value that is not a JSON object is rejected. A legacy bare commitment ID is not
   * accepted here; that remains the deprecated Go setter.
   */
  withContractAppliedObject(elements: ContractAppliedElement[]): this {
    const objectJson = formatContractApplied(elements);
    this.record.contractApplied = objectJson;
    return this;
  }

  /**
   * Sets the FOCUS 1.4 CommitmentProgramEligibilityDetails column, a JSON object such as
   * {"CommitmentPrograms":[{"ProgramType":"Savings Plan"}]}. Throws a ValidationError
   * unless the value parses to a JSON object (not an array, null, or a scalar).
   */
  withCommitmentProgramEligibilityDetails(detailsJson: string): this {
    let parsed: unknown;
    try {
      parsed = JSON.parse(detailsJson);
    } catch {
      throw new ValidationError(
        "Commitment program eligibility details must be well-formed JSON",
        "commitmentProgramEligibilityDetails",
      );
    }
    if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
      throw new ValidationError(
        "Commitment program eligibility details must be a JSON object",
        "commitmentProgramEligibilityDetails",
      );
    }
    this.record.commitmentProgramEligibilityDetails = detailsJson;
    return this;
  }

  /**
   * Sets the FOCUS 1.5 AllocatedServiceName: the service that receives cost in a split
   * cost allocation. Pair it with an allocated method ID; the Go validator rejects it
   * without one.
   */
  withAllocatedServiceName(serviceName: string): this {
    if (!serviceName || serviceName.trim() === '') {
      throw new ValidationError("Allocated service name cannot be empty", "allocatedServiceName");
    }
    this.record.allocatedServiceName = serviceName;
    return this;
  }

  /**
   * Sets the FOCUS 1.5 PrincipalId. It is an identifier, never a secret that
   * authenticates a request.
   */
  withPrincipalId(principalId: string): this {
    if (!principalId || principalId.trim() === '') {
      throw new ValidationError("Principal ID cannot be empty", "principalId");
    }
    this.record.principalId = principalId;
    return this;
  }

  /**
   * Sets the FOCUS 1.5 CredentialId: the credential's identifier, never the credential
   * value itself.
   */
  withCredentialId(credentialId: string): this {
    if (!credentialId || credentialId.trim() === '') {
      throw new ValidationError("Credential ID cannot be empty", "credentialId");
    }
    this.record.credentialId = credentialId;
    return this;
  }

  /**
   * Sets the FOCUS 1.5 RequesterDetails column, a JSON array such as
   * [{"key":"Principal","value":{"Type":"User"}}]. Throws a ValidationError unless the
   * value parses to a JSON array; the Go validator checks the full FOCUS schema. The
   * value can identify a person, so the error never quotes it and callers should not
   * log it.
   */
  withRequesterDetails(detailsJson: string): this {
    let parsed: unknown;
    try {
      parsed = JSON.parse(detailsJson);
    } catch {
      throw new ValidationError("Requester details must be well-formed JSON", "requesterDetails");
    }
    if (!Array.isArray(parsed)) {
      throw new ValidationError("Requester details must be a JSON array", "requesterDetails");
    }
    this.record.requesterDetails = detailsJson;
    return this;
  }

  build(): FocusCostRecord {
    // Create a copy to prevent mutation issues when reusing the builder
    return clone(FocusCostRecordSchema, this.record);
  }
}
