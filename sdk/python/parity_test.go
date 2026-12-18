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

func TestValidationParity(t *testing.T) {
	data, err := os.ReadFile("tests/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Type  string          `json:"type"`
		Input json.RawMessage `json:"input"`
		Field string          `json:"field"`
	}
	if err = json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Type+"/"+tc.Field, func(t *testing.T) {
			var got error
			switch tc.Type {
			case "GetProjectedCostRequest":
				got = checkMessage(t, tc.Input, &pbc.GetProjectedCostRequest{}, pluginsdk.ValidateProjectedCostRequest)
			case "GetActualCostRequest":
				got = checkMessage(t, tc.Input, &pbc.GetActualCostRequest{}, pluginsdk.ValidateActualCostRequest)
			case "GetProjectedCostResponse":
				got = checkMessage(
					t,
					tc.Input,
					&pbc.GetProjectedCostResponse{},
					pluginsdk.ValidateGetProjectedCostResponse,
				)
			case "GetActualCostResponse":
				got = checkMessage(t, tc.Input, &pbc.GetActualCostResponse{}, pluginsdk.ValidateActualCostResponse)
			case "EstimateCostResponse":
				got = checkMessage(t, tc.Input, &pbc.EstimateCostResponse{}, pluginsdk.ValidateEstimateCostResponse)
			default:
				t.Fatalf("unknown type %s", tc.Type)
			}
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
