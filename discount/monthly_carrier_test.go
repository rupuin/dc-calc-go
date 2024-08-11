package discount

import (
	"reflect"
	"testing"

	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
)

func TestNewMonthlyCarrier(t *testing.T) {
	mc := NewMonthlyCarrier("DPD", "XL", 3)
	mcExpected := &MonthlyCarrier{
		Code:        "DPD",
		PackageSize: "XL",
		Frequency:   3,
	}
	if !reflect.DeepEqual(mcExpected, mc) {
		t.Errorf("expected: %v, got: %v", mcExpected, mc)
	}
}

func TestMcIsApplicable(t *testing.T) {
	subtests := []struct {
		name           string
		mc             MonthlyCarrier
		input          transaction.Transaction
		expectedResult bool
	}{
		{
			name: "Applicable",
			mc: MonthlyCarrier{
				Code:        "DPD",
				PackageSize: "M",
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
			name: "Not applicable, carrier doesn't match",
			mc: MonthlyCarrier{
				Code:        "UPS",
				PackageSize: "M",
			},
			input: transaction.Transaction{
				Date:        "2024-08-10",
				PackageSize: "M",
				Carrier:     "DPD",
				Price:       10,
			},
			expectedResult: false,
		},
		{
			name: "Not applicable, pkg size doesn't match",
			mc: MonthlyCarrier{
				Code:        "DPD",
				PackageSize: "M",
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
			result := subtest.mc.IsApplicable(subtest.input)

			if !reflect.DeepEqual(subtest.expectedResult, result) {
				t.Errorf("expected: %v, got: %v", subtest.expectedResult, result)
			}
		})
	}
}

func TestMcApply(t *testing.T) {
	subtests := []struct {
		name           string
		mc             MonthlyCarrier
		input          transaction.Transaction
		expectedResult float64
		isErrExpected  bool
	}{
		{
			name: "Applied",
			mc: MonthlyCarrier{
				Code:             "DPD",
				PackageSize:      "L",
				Frequency:        4,
				PrevMonthApplied: 0,
				Counter:          3,
			},
			input: transaction.Transaction{
				Date:        "2024-08-10",
				PackageSize: "L",
				Carrier:     "DPD",
				Price:       10,
			},
			expectedResult: 10,
			isErrExpected:  false,
		},
		{
			name: "Applied, month changed",
			mc: MonthlyCarrier{
				Code:             "DPD",
				PackageSize:      "L",
				Frequency:        4,
				PrevMonthApplied: 7,
				Counter:          3,
			},
			input: transaction.Transaction{
				Date:        "2024-08-10",
				PackageSize: "L",
				Carrier:     "DPD",
				Price:       5,
			},
			expectedResult: 5,
			isErrExpected:  false,
		},
		{
			name: "Not applied, frequency not reached",
			mc: MonthlyCarrier{
				Code:             "DPD",
				PackageSize:      "L",
				Frequency:        4,
				PrevMonthApplied: 0,
				Counter:          2,
			},
			input: transaction.Transaction{
				Date:        "2024-08-10",
				PackageSize: "L",
				Carrier:     "DPD",
				Price:       10,
			},
			expectedResult: 0,
			isErrExpected:  false,
		},
		{
			name: "Not applied, month did not change",
			mc: MonthlyCarrier{
				Code:             "DPD",
				PackageSize:      "L",
				Frequency:        4,
				PrevMonthApplied: 8,
				Counter:          4,
			},
			input: transaction.Transaction{
				Date:        "2024-08-10",
				PackageSize: "L",
				Carrier:     "DPD",
				Price:       10,
			},
			expectedResult: 0,
			isErrExpected:  false,
		},
		{
			name: "Not applied, date error",
			mc: MonthlyCarrier{
				Code:             "DPD",
				PackageSize:      "L",
				Frequency:        4,
				PrevMonthApplied: 0,
				Counter:          4,
			},
			input: transaction.Transaction{
				Date:        "2024-088-10",
				PackageSize: "L",
				Carrier:     "DPD",
				Price:       10,
			},
			expectedResult: 0,
			isErrExpected:  true,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			result, err := subtest.mc.Apply(subtest.input, []carrier.Carrier{})

			if !reflect.DeepEqual(subtest.expectedResult, result) {
				t.Errorf("expected result: %v, got: %v", subtest.expectedResult, result)
			}

			if (err != nil) != subtest.isErrExpected {
				t.Errorf("is expected error: %v, got: %v", subtest.isErrExpected, err)
			}
		})
	}
}
