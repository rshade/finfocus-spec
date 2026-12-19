package python_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

func checkMessage[T proto.Message](t *testing.T, input []byte, msg T, validate func(T) error) error {
	t.Helper()
	if err := protojson.Unmarshal(input, msg); err != nil {
		t.Fatal(err)
	}
	return validate(msg)
}

type validationCase struct {
	Type    string          `json:"type"`
	Lenient bool            `json:"lenient"`
	Input   json.RawMessage `json:"input"`
	Field   string          `json:"field"`
}

func (c validationCase) name() string {
	if c.Lenient {
		return c.Type + "/lenient/" + c.Field
	}
	return c.Type + "/" + c.Field
}

func (c validationCase) check(t *testing.T) error {
	t.Helper()
	if c.Lenient {
		if c.Type != "GetProjectedCostRequest" {
			t.Fatalf("%s has no lenient rule", c.Type)
		}
		return checkMessage(t, c.Input, &pbc.GetProjectedCostRequest{}, pluginsdk.ValidateProjectedCostRequestLenient)
	}
	switch c.Type {
	case "GetProjectedCostRequest":
		return checkMessage(t, c.Input, &pbc.GetProjectedCostRequest{}, pluginsdk.ValidateProjectedCostRequest)
	case "GetActualCostRequest":
		return checkMessage(t, c.Input, &pbc.GetActualCostRequest{}, pluginsdk.ValidateActualCostRequest)
	case "GetProjectedCostResponse":
		return checkMessage(t, c.Input, &pbc.GetProjectedCostResponse{}, pluginsdk.ValidateGetProjectedCostResponse)
	case "GetActualCostResponse":
		return checkMessage(t, c.Input, &pbc.GetActualCostResponse{}, pluginsdk.ValidateActualCostResponse)
	case "EstimateCostResponse":
		return checkMessage(t, c.Input, &pbc.EstimateCostResponse{}, pluginsdk.ValidateEstimateCostResponse)
	}
	t.Fatalf("unknown type %s", c.Type)
	return nil
}

func TestValidationParity(t *testing.T) {
	data, err := os.ReadFile("tests/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []validationCase
	if err = json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.name(), func(t *testing.T) {
			got := tc.check(t)
			// Go errors sometimes omit the parent path.
			field := tc.Field[strings.LastIndex(tc.Field, ".")+1:]
			if got != nil && !strings.Contains(got.Error(), field) {
				t.Fatalf("expected failing field %q, got %v", field, got)
			}
			if (got != nil) != (tc.Field != "") {
				t.Fatalf("expected failing field %q, got %v", tc.Field, got)
			}
		})
	}
}
