package calculator

import (
	"math"
	"reflect"
	"testing"

	"github.com/rupuin/dc-calc-go/carrier"
	"github.com/rupuin/dc-calc-go/discount"
	"github.com/rupuin/dc-calc-go/transaction"
)

func TestNewCalculator(t *testing.T) {
	discounts := discount.CreateDiscounts()
	tracker := discount.NewTracker()
	calc := New(discounts, tracker)
	calcExpected := &Calculator{
		Discounts:    discounts,
		LimitTracker: tracker,
	}

	if !reflect.DeepEqual(calcExpected, calc) {
		t.Errorf("expected: %v, got: %v", calcExpected, calc)
	}
}

func TestStart(t *testing.T) {
	tracker := discount.NewTracker()
	carriers := []carrier.Carrier{
		{Code: "DPD", Pricing: map[string]float64{"S": 1.5, "M": 4.9, "L": 6.9}},
		{Code: "UPS", Pricing: map[string]float64{"S": 2, "M": 3, "L": 4}},
	}

	subtests := []struct {
		name           string
		txn            transaction.Transaction
		discounts      []discount.Discount
		expectedResult float64
		isErrExpected  bool
	}{
		{
			name: "Price > 0, cheapest package",
			discounts: []discount.Discount{
				discount.NewCheapestPackage("S"),
				discount.NewMonthlyCarrier("DPD", "M", 3),
			},
			txn: transaction.Transaction{
				Date:        "2002-04-12",
				Carrier:     "DPD",
				PackageSize: "S",
				Price:       2.1,
			},
			expectedResult: math.Round((2.1-1.5)*100) / 100,
			isErrExpected:  false,
		},
		{
			name: "Price > 0, cheapest package, month changed",
			discounts: []discount.Discount{
				discount.NewCheapestPackage("S"),
				discount.NewMonthlyCarrier("DPD", "M", 3),
			},
			txn: transaction.Transaction{
				Date:        "2002-05-12",
				Carrier:     "DPD",
				PackageSize: "S",
				Price:       2.1,
			},
			expectedResult: math.Round((2.1-1.5)*100) / 100,
			isErrExpected:  false,
		},
		{
			name: "Price > 0, monthly carrier",
			discounts: []discount.Discount{
				discount.NewCheapestPackage("S"),
				&discount.MonthlyCarrier{
					Code:             "DPD",
					PackageSize:      "L",
					Frequency:        5,
					PrevMonthApplied: 3,
					Counter:          4,
				},
			},
			txn: transaction.Transaction{
				Date:        "2002-04-12",
				Carrier:     "DPD",
				PackageSize: "L",
				Price:       6.9,
			},
			expectedResult: 6.9,
			isErrExpected:  false,
		},
		{
			name: "Price > 0, monthly carrier, counter too low",
			discounts: []discount.Discount{
				discount.NewCheapestPackage("S"),
				&discount.MonthlyCarrier{
					Code:             "DPD",
					PackageSize:      "L",
					Frequency:        5,
					PrevMonthApplied: 3,
					Counter:          3,
				},
			},
			txn: transaction.Transaction{
				Date:        "2002-04-12",
				Carrier:     "DPD",
				PackageSize: "L",
				Price:       6.9,
			},
			expectedResult: 0,
			isErrExpected:  false,
		},
		{
			name:      "Price == 0",
			discounts: discount.CreateDiscounts(),
			txn: transaction.Transaction{
				Date:        "2002-04-12",
				Carrier:     "DPD",
				PackageSize: "S",
				Price:       0,
			},
			expectedResult: 0,
			isErrExpected:  false,
		},
		{
			name:      "Cannot parse month",
			discounts: discount.CreateDiscounts(),
			txn: transaction.Transaction{
				Date:        "2002-13-12",
				Carrier:     "DPD",
				PackageSize: "S",
				Price:       2.1,
			},
			expectedResult: 0,
			isErrExpected:  true,
		},
		{
			name:      "Package not found",
			discounts: discount.CreateDiscounts(),
			txn: transaction.Transaction{
				Date:        "2002-04-12",
				Carrier:     "DPD",
				PackageSize: "XL",
				Price:       2,
			},
			expectedResult: 0,
			isErrExpected:  false,
		},
		{
			name:      "Carrier not found",
			discounts: discount.CreateDiscounts(),
			txn: transaction.Transaction{
				Date:        "2002-04-12",
				Carrier:     "CUSPS",
				PackageSize: "M",
				Price:       2,
			},
			expectedResult: 0,
			isErrExpected:  false,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			calc := New(subtest.discounts, tracker)
			result, err := calc.Start(subtest.txn, carriers)

			if subtest.expectedResult != math.Round(result*100)/100 {
				t.Errorf("expected: %v, got: %v", subtest.expectedResult, result)
			}

			if (err != nil) != subtest.isErrExpected {
				t.Errorf("is error expected: %v, got: %v", subtest.isErrExpected, err)
			}

		})
	}
}
