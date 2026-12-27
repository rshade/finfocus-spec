package pricing

import (
	"encoding/json"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/rshade/finfocus-spec/schemas"
)

// getCompiledSchema returns the compiled JSON schema for PricingSpec validation.
func getCompiledSchema() (*jsonschema.Schema, error) {
	var schemaDoc any
	if err := json.Unmarshal([]byte(schemas.PricingSpec()), &schemaDoc); err != nil {
		return nil, fmt.Errorf("failed to unmarshal schema: %w", err)
	}

	c := jsonschema.NewCompiler()
	if err := c.AddResource("schema.json", schemaDoc); err != nil {
		return nil, fmt.Errorf("failed to add schema resource: %w", err)
	}
	s, err := c.Compile("schema.json")
	if err != nil {
		return nil, fmt.Errorf("failed to compile schema: %w", err)
	}
	return s, nil
}

// ValidatePricingSpec validates a PricingSpec JSON document against the schema.
func ValidatePricingSpec(doc []byte) error {
	compiled, err := getCompiledSchema()
	if err != nil {
		return err
	}
	var v interface{}
	if unmarshalErr := json.Unmarshal(doc, &v); unmarshalErr != nil {
		return fmt.Errorf("invalid json: %w", unmarshalErr)
	}
	return compiled.Validate(v)
}
