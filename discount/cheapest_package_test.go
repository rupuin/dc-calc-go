package discount

import (
	"reflect"
	"testing"

	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
)

func TestNewCheapestPackage(t *testing.T) {
	cp := NewCheapestPackage("M")
	cpExpected := &CheapestPackage{Size: "M"}
	if !reflect.DeepEqual(cpExpected, cp) {
		t.Errorf("expected: %v, got: %v", cpExpected, cp)
	}
}

func TestCpIsApplicable(t *testing.T) {
	subtests := []struct {
		name           string
		cp             CheapestPackage
		input          transaction.Transaction
		expectedResult bool
	}{
		{
			name: "Applicable",
			cp: CheapestPackage{
				Size: "M",
			},
			input: transaction.Transaction{
				Date:        "2024-08-10",
				PackageSize: "M",
				Carrier:     "DPD",
				Price:       10,
			},
			expectedResult: true,
		},
		{
			name: "Not applicable, pkg size doesn't match",
			cp: CheapestPackage{
				Size: "M",
			},
			input: transaction.Transaction{
				Date:        "2024-08-10",
				PackageSize: "S",
				Carrier:     "DPD",
				Price:       10,
			},
			expectedResult: false,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			result := subtest.cp.IsApplicable(subtest.input)

			if !reflect.DeepEqual(subtest.expectedResult, result) {
				t.Errorf("expected: %v, got: %v", subtest.expectedResult, result)
			}
		})
	}
}

func TestCpApply(t *testing.T) {
	carriers := []carrier.Carrier{
		{Code: "DPD", Pricing: map[string]float64{"S": 1.5, "M": 4.9, "L": 6.9}},
		{Code: "UPS", Pricing: map[string]float64{"S": 2, "M": 3, "L": 4}},
	}
	subtests := []struct {
		name           string
		cp             CheapestPackage
		input          transaction.Transaction
		expectedResult float64
		isErrExpected  bool
	}{
		{
			name: "Applied",
			cp:   CheapestPackage{Size: "M"},
			input: transaction.Transaction{
				Date:        "2024-08-10",
				PackageSize: "M",
				Carrier:     "DPD",
				Price:       10,
			},
			expectedResult: 7,
			isErrExpected:  false,
		},
		{
			name: "Applied, wrong pkg size (IsApplicable() not called)",
			cp:   CheapestPackage{Size: "S"},
			input: transaction.Transaction{
				Date:        "2024-08-10",
				PackageSize: "L",
				Carrier:     "DPD",
				Price:       5,
			},
			expectedResult: 3.5,
			isErrExpected:  false,
		},
		{
			name: "Not applied, wrong pkg size (IsApplicable() called)",
			cp:   CheapestPackage{Size: "S"},
			input: transaction.Transaction{
				Date:        "2024-08-10",
				PackageSize: "L",
				Carrier:     "DPD",
				Price:       5,
			},
			expectedResult: 0,
			isErrExpected:  false,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			result, err := subtest.cp.Apply(subtest.input, carriers)

			if subtest.name != "Not applied, wrong pkg size (IsApplicable() called)" {
				if !reflect.DeepEqual(subtest.expectedResult, result) {
					t.Errorf("expected result: %v, got: %v", subtest.expectedResult, result)
				}

				if (err != nil) != subtest.isErrExpected {
					t.Errorf("is expected error: %v, got: %v", subtest.isErrExpected, err)
				}
			}

			if subtest.cp.IsApplicable(subtest.input) {
				if !reflect.DeepEqual(subtest.expectedResult, result) {
					t.Errorf("expected result: %v, got: %v", subtest.expectedResult, result)
				}

				if (err != nil) != subtest.isErrExpected {
					t.Errorf("is expected error: %v, got: %v", subtest.isErrExpected, err)
				}
			}

		})
	}
}
