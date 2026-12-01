package jsonint_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/seanlee0923/ocpp/internal/jsonint"
	"github.com/seanlee0923/ocpp/v201"
)

type inner struct {
	Count int `json:"count"`
}

type payload struct {
	Required int     `json:"required"`
	Optional *int    `json:"optional,omitempty"`
	List     []int   `json:"list,omitempty"`
	Nested   *inner  `json:"nested,omitempty"`
	Items    []inner `json:"items,omitempty"`
	Ratio    float64 `json:"ratio,omitempty"`
	Data     any     `json:"data,omitempty"`
	Untagged int
	ByName   map[string]int `json:"byName,omitempty"`
	Skipped  int            `json:"-"`
}

func TestUnmarshalAcceptsIntegralNumbersForIntegerFields(t *testing.T) {
	data := []byte(`{
		"required": 20000.0,
		"optional": 2e4,
		"list": [1.0, 2.00, 3E0],
		"nested": {"count": -5.0},
		"items": [{"count": 0.0}, {"count": 1.5e1}],
		"ratio": 1.5,
		"data": {"vendor": 7.0},
		"Untagged": 9.0,
		"byName": {"a": 10.0}
	}`)
	var got payload
	if err := jsonint.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	optional := 20000
	want := payload{
		Required: 20000,
		Optional: &optional,
		List:     []int{1, 2, 3},
		Nested:   &inner{Count: -5},
		Items:    []inner{{Count: 0}, {Count: 15}},
		Ratio:    1.5,
		Data:     map[string]any{"vendor": 7.0},
		Untagged: 9,
		ByName:   map[string]int{"a": 10},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func TestUnmarshalMatchesFieldNamesCaseInsensitively(t *testing.T) {
	var got payload
	if err := jsonint.Unmarshal([]byte(`{"REQUIRED": 3.0}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.Required != 3 {
		t.Fatalf("Required = %d, want 3", got.Required)
	}
}

func TestUnmarshalKeepsExactLiteralBeyondFloatPrecision(t *testing.T) {
	// 2^53 + 1 is not representable as a float64; stripping the zero
	// fraction textually must not round it to 2^53.
	var got payload
	if err := jsonint.Unmarshal([]byte(`{"required": 9007199254740993.000}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.Required != 9007199254740993 {
		t.Fatalf("Required = %d, want 9007199254740993", got.Required)
	}
}

func TestUnmarshalRejectsNonIntegralAndOutOfRangeNumbers(t *testing.T) {
	for _, raw := range []string{
		`{"required": 1.5}`,
		`{"required": 1e30}`,
		`{"required": 1e400}`,
		`{"required": "1"}`,
		`{"optional": 2.5}`,
	} {
		var got payload
		err := jsonint.Unmarshal([]byte(raw), &got)
		var typeErr *json.UnmarshalTypeError
		if !errors.As(err, &typeErr) {
			t.Errorf("%s: error = %v, want *json.UnmarshalTypeError", raw, err)
		}
	}
}

func TestUnmarshalPassesThroughSyntaxErrors(t *testing.T) {
	var got payload
	err := jsonint.Unmarshal([]byte(`{"required": 1.0`), &got)
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("error = %v, want *json.SyntaxError", err)
	}
}

func TestUnmarshalResetsTargetBeforeRetrying(t *testing.T) {
	// "items" decodes successfully on the first attempt (before "required"
	// fails); the retry must start from a zero value, not append to it.
	got := payload{Items: []inner{{Count: 99}}, Ratio: 2}
	if err := jsonint.Unmarshal([]byte(`{"items":[{"count":1}],"required":1.0}`), &got); err != nil {
		t.Fatal(err)
	}
	want := payload{Required: 1, Items: []inner{{Count: 1}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func TestUnmarshalRejectsNonPointerTarget(t *testing.T) {
	var got payload
	if err := jsonint.Unmarshal([]byte(`{"required": 1.0}`), got); err == nil {
		t.Fatal("non-pointer target accepted")
	}
}

func TestUnmarshalLeavesCustomDataUntouched(t *testing.T) {
	data := []byte(`{
		"evseId": 1.0,
		"chargingNeeds": {
			"requestedEnergyTransfer": "AC_three_phase",
			"acChargingParameters": {"energyAmount": 20000.0, "evMinCurrent": 6, "evMaxCurrent": 32, "evMaxVoltage": 400},
			"customData": {"vendorId": "v", "raw": 1.0}
		}
	}`)
	var request v201.NotifyEVChargingNeedsRequest
	if err := request.ValidateJSON(data); err != nil {
		t.Fatal(err)
	}
	if err := jsonint.Unmarshal(data, &request); err != nil {
		t.Fatal(err)
	}
	if request.EVSEID != 1 || request.ChargingNeeds.AcChargingParameters.EnergyAmount != 20000 {
		t.Fatalf("request = %#v", request)
	}
	if got := string(request.ChargingNeeds.CustomData.Extra["raw"]); got != "1.0" {
		t.Fatalf("customData raw = %s, want the vendor literal 1.0 unchanged", got)
	}
}
