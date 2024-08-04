package carrier

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestCarrierUnmarshall(t *testing.T) {
	c := Carrier{
		Code:    "test",
		Pricing: map[string]float32{"S": 1.1, "M": 3.1, "L": 5},
	}
	marshalledData, _ := json.Marshal(c)

	subtests := []struct {
		name     string
		expected Carrier
	}{
		{
			name:     "unmarshall",
			expected: c,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			switch subtest.name {
			case "Unmarshall":
				var unmarshalledData Carrier
				err := json.Unmarshal(marshalledData, &unmarshalledData)
				if err != nil {
					t.Errorf("failed to unmarshall carrier")
				}
				if !reflect.DeepEqual(subtest.expected, unmarshalledData) {
					t.Errorf("expected: %v, got: %v", subtest.expected, unmarshalledData)
				}
			}
		})
	}

}

func TestParseCarriers(t *testing.T) {
	validJson := `[{"code": "DPD", "pricing": { "S": 1.5, "M": 4.9, "L": 6.9 }},
					{ "code": "UPS", "pricing": { "S": 2, "M": 3, "L": 4 } }]`

	validJsonFoundDuplicate := `[{"code": "DPD", "pricing": { "S": 1.5, "M": 4.9, "L": 6.9 }},
								{"code": "DPD", "pricing": { "S": 1.5, "M": 4.9, "L": 6.9 }},
								{"code": "UPS", "pricing": { "S": 2, "M": 3, "L": 4 } }]`

	invalidJsonMissingQuote := `[{"code: "DPD", "pricing": { "S": 1.5, "M": 4.9, "L": 6.9 }},
								{"code": "UPS", "pricing": { "S": 2, "M": 3, "L": 4 } }]`

	invalidJsonMissingBrace := `["code": "DPD", "pricing": { "S": 1.5, "M": 4.9, "L": 6.9 }},
								{"code": "UPS", "pricing": { "S": 2, "M": 3, "L": 4 } }]`

	subtests := []struct {
		name             string
		input            string
		expectedCarriers []Carrier
		isErrExpected    bool
	}{
		{
			name:  "Valid JSON",
			input: validJson,
			expectedCarriers: []Carrier{
				{Code: "DPD", Pricing: map[string]float32{"S": 1.5, "M": 4.9, "L": 6.9}},
				{Code: "UPS", Pricing: map[string]float32{"S": 2, "M": 3, "L": 4}},
			},
			isErrExpected: false,
		},
		{
			name:             "Valid JSON found duplicate",
			input:            validJsonFoundDuplicate,
			expectedCarriers: nil,
			isErrExpected:    true,
		},
		{
			name:             "Invalid JSON missing quote mark",
			input:            invalidJsonMissingQuote,
			expectedCarriers: nil,
			isErrExpected:    true,
		},
		{
			name:             "Invalid JSON missing curly brace",
			input:            invalidJsonMissingBrace,
			expectedCarriers: nil,
			isErrExpected:    true,
		},
		{
			name:             "File not found",
			input:            "",
			expectedCarriers: nil,
			isErrExpected:    true,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {

			tempFile, err := os.CreateTemp("", "carriers-*.json")
			if err != nil {
				t.Fatalf("failed to create temp JSON file: %v", err)
			}
			defer os.Remove(tempFile.Name())

			if _, err := tempFile.WriteString(subtest.input); err != nil {
				t.Fatalf("failed to write to temp JSON file: %v", err)
			}
			if err := tempFile.Close(); err != nil {
				t.Fatalf("failed to close temp file: %v", err)
			}

			switch subtest.name {
			case "Valid JSON":
				carriers, err := ParseCarriers(tempFile.Name())

				if (err != nil) != subtest.isErrExpected {
					t.Errorf("is error expected: %v, got: %v", subtest.isErrExpected, err)
				}
				if !reflect.DeepEqual(subtest.expectedCarriers, carriers) {
					t.Errorf("expected: %v, got: %v", subtest.expectedCarriers, carriers)
				}

			case "Valid JSON found duplicate":
				carriers, err := ParseCarriers(tempFile.Name())

				if (err != nil) != subtest.isErrExpected {
					t.Errorf("is error expected: %v, got: %v", subtest.isErrExpected, err)
				}
				if !reflect.DeepEqual(subtest.expectedCarriers, carriers) {
					t.Errorf("expected: %v, got: %v", subtest.expectedCarriers, carriers)
				}

			case "Invalid JSON missing quote mark":
				carriers, err := ParseCarriers(tempFile.Name())

				if !reflect.DeepEqual(subtest.expectedCarriers, carriers) {
					t.Errorf("expected: %v, got: %v", subtest.expectedCarriers, carriers)
				}
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("is error expected: %v, got: %v", subtest.isErrExpected, err)
				}

			case "Invalid JSON missing curly brace":
				carriers, err := ParseCarriers(tempFile.Name())

				if !reflect.DeepEqual(subtest.expectedCarriers, carriers) {
					t.Errorf("expected: %v, got: %v", subtest.expectedCarriers, carriers)
				}
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("is error expected: %v, got: %v", subtest.isErrExpected, err)
				}

			case "File not found":
				carriers, err := ParseCarriers("non-existant.json")

				if !reflect.DeepEqual(subtest.expectedCarriers, carriers) {
					t.Errorf("expected: %v, got: %v", subtest.expectedCarriers, carriers)
				}
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("is error expected: %v, got: %v", subtest.isErrExpected, err)
				}
			}
		})
	}
}
