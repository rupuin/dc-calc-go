package transaction

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/aisng/dc-calc-go/carrier"
)

func TestNewTransaction(t *testing.T) {
	txn := NewTransaction()
	txnExpected := &Transaction{}
	if !reflect.DeepEqual(txnExpected, txn) {
		t.Errorf("expected: %v, got: %v", txnExpected, txn)
	}
}

func TestApplyDiscount(t *testing.T) {
	subtests := []struct {
		name             string
		txn              *Transaction
		input            float64
		expectedPrice    float64
		expectedDiscount float64
	}{
		{
			name: "Applicable, non zero price",
			txn: &Transaction{
				Date:        "2024-08-10",
				PackageSize: "M",
				Carrier:     "DPD",
				Price:       10,
				Discount:    0,
			},
			input:            3,
			expectedPrice:    10 - 3,
			expectedDiscount: 3,
		},
		{
			name: "Not applicable, zero price",
			txn: &Transaction{
				Date:        "2024-08-10",
				PackageSize: "S",
				Carrier:     "DPD",
				Price:       0,
				Discount:    0,
			},
			input:            5,
			expectedPrice:    0,
			expectedDiscount: 0,
		},
		{
			name: "Not applicable, discount greater than price",
			txn: &Transaction{
				Date:        "2024-08-10",
				PackageSize: "L",
				Carrier:     "DPD",
				Price:       20,
				Discount:    0,
			},
			input:            30,
			expectedPrice:    20,
			expectedDiscount: 0,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			switch subtest.name {
			case "Applicable, non zero price":
				subtest.txn.ApplyDiscount(subtest.input)
				if !reflect.DeepEqual(subtest.expectedPrice, subtest.txn.Price) {
					t.Errorf("expected: %v, got: %v", subtest.expectedPrice, subtest.txn.Price)
				}
				if !reflect.DeepEqual(subtest.expectedDiscount, subtest.txn.Discount) {
					t.Errorf("expected: %v, got: %v", subtest.expectedDiscount, subtest.txn.Discount)
				}
			case "Not applicable, zero price":
				subtest.txn.ApplyDiscount(subtest.input)
				if !reflect.DeepEqual(subtest.expectedPrice, subtest.txn.Price) {
					t.Errorf("expected: %v, got: %v", subtest.expectedPrice, subtest.txn.Price)
				}
				if !reflect.DeepEqual(subtest.expectedDiscount, subtest.txn.Discount) {
					t.Errorf("expected: %v, got: %v", subtest.expectedDiscount, subtest.txn.Discount)
				}
			case "Not applicable, discount greater than price":
				subtest.txn.ApplyDiscount(subtest.input)
				if !reflect.DeepEqual(subtest.expectedPrice, subtest.txn.Price) {
					t.Errorf("expected: %v, got: %v", subtest.expectedPrice, subtest.txn.Price)
				}
				if !reflect.DeepEqual(subtest.expectedDiscount, subtest.txn.Discount) {
					fmt.Println(subtest.txn)
					t.Errorf("expected: %v, got: %v", subtest.expectedDiscount, subtest.txn.Discount)
				}
			}
		})
	}

}

func TestGetPrice(t *testing.T) {
	subtests := []struct {
		name          string
		txn           *Transaction
		input         []carrier.Carrier
		expectedPrice float64
	}{
		{
			name: "Price found case matching",
			txn: &Transaction{
				Date:        "2022-08-04",
				PackageSize: "L",
				Carrier:     "DPD",
			},
			input: []carrier.Carrier{
				{Code: "DPD", Pricing: map[string]float64{"S": 1.5, "M": 4.9, "L": 6.9}},
				{Code: "UPS", Pricing: map[string]float64{"S": 2, "M": 3, "L": 4}},
			},
			expectedPrice: 6.9,
		},
		{
			name: "Price found case not matching",
			txn: &Transaction{
				Date:        "2022-08-04",
				PackageSize: "l",
				Carrier:     "dpd",
			},
			input: []carrier.Carrier{
				{Code: "DPD", Pricing: map[string]float64{"S": 1.5, "M": 4.9, "L": 6.9}},
				{Code: "UPS", Pricing: map[string]float64{"S": 2, "M": 3, "L": 4}},
			},
			expectedPrice: 6.9,
		},
		{
			name: "Price not found in carrier",
			txn: &Transaction{
				Date:        "2022-08-04",
				PackageSize: "L",
				Carrier:     "DPD",
			},
			input: []carrier.Carrier{
				{Code: "DPD", Pricing: map[string]float64{"S": 1.5, "M": 4.9}},
				{Code: "UPS", Pricing: map[string]float64{"S": 2, "M": 3}},
			},
			expectedPrice: 0,
		},
		{
			name: "Price not found incorrect pkg size",
			txn: &Transaction{
				Date:        "2022-08-04",
				PackageSize: "LO",
				Carrier:     "DPD",
			},
			input: []carrier.Carrier{
				{Code: "DPD", Pricing: map[string]float64{"S": 1.5, "M": 4.9, "L": 6.9}},
				{Code: "UPS", Pricing: map[string]float64{"S": 2, "M": 3, "L": 4}},
			},
			expectedPrice: 0,
		},
		{
			name: "Price not found incorrect carrier",
			txn: &Transaction{
				Date:        "2022-08-04",
				PackageSize: "M",
				Carrier:     "CUSPS",
			},
			input: []carrier.Carrier{
				{Code: "DPD", Pricing: map[string]float64{"S": 1.5, "M": 4.9, "L": 6.9}},
				{Code: "UPS", Pricing: map[string]float64{"S": 2, "M": 3, "L": 4}},
			},
			expectedPrice: 0,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			switch subtest.name {
			case "Price found case matching":
				subtest.txn.GetPrice(subtest.input)
				fmt.Println(subtest.txn)
				if !reflect.DeepEqual(subtest.expectedPrice, subtest.txn.Price) {
					t.Errorf("expected: %v, got: %v", subtest.expectedPrice, subtest.txn.Price)
				}
			case "Price found case not matching":
				subtest.txn.GetPrice(subtest.input)
				fmt.Println(subtest.txn)
				if !reflect.DeepEqual(subtest.expectedPrice, subtest.txn.Price) {
					t.Errorf("expected: %v, got: %v", subtest.expectedPrice, subtest.txn.Price)
				}
			case "Price not found among carriers":
				subtest.txn.GetPrice(subtest.input)
				if !reflect.DeepEqual(subtest.expectedPrice, subtest.txn.Price) {
					t.Errorf("expected: %v, got: %v", subtest.expectedPrice, subtest.txn.Price)
				}
			case "Price not found incorrect pkg size":
				subtest.txn.GetPrice(subtest.input)
				if !reflect.DeepEqual(subtest.expectedPrice, subtest.txn.Price) {
					t.Errorf("expected: %v, got: %v", subtest.expectedPrice, subtest.txn.Price)
				}
			case "Price not found incorrect carrier":
				subtest.txn.GetPrice(subtest.input)
				if !reflect.DeepEqual(subtest.expectedPrice, subtest.txn.Price) {
					t.Errorf("expected: %v, got: %v", subtest.expectedPrice, subtest.txn.Price)
				}
			}
		})
	}
}

func TestParseFromLine(t *testing.T) {
	subtests := []struct {
		name     string
		input    string
		expected *Transaction
	}{
		{
			name:  "Valid line",
			input: "2022-08-04 M DPD",
			expected: &Transaction{
				Date:        "2022-08-04",
				PackageSize: "M",
				Carrier:     "DPD",
			},
		},
		{
			name:  "Valid line, invalid date",
			input: "20222-08-04 M DPD",
			expected: &Transaction{
				Date:        "20222-08-04",
				PackageSize: "M",
				Carrier:     "DPD",
			},
		},
		{
			name:  "Invalid line, missing date",
			input: "  M DPD",
			expected: &Transaction{
				Date:        "M",
				PackageSize: "DPD",
			},
		},
		{
			name:  "Invalid line, missing pkg size",
			input: "2022-08-04 DPD",
			expected: &Transaction{
				Date:        "2022-08-04",
				PackageSize: "DPD",
			},
		},
		{
			name:  "Invalid line, missing carrier",
			input: "2022-08-04 L",
			expected: &Transaction{
				Date:        "2022-08-04",
				PackageSize: "L",
			},
		},
		{
			name:     "Empty line", // will not be passed to parseFromLine
			input:    "",
			expected: &Transaction{},
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			txn := NewTransaction()

			switch subtest.name {
			case "Valid line":
				txn.parseFromLine(subtest.input)
				if !reflect.DeepEqual(subtest.expected, txn) {
					t.Errorf("expected: %v, got: %v", subtest.expected, txn)
				}
			case "Valid line, invalid date":
				txn.parseFromLine(subtest.input)
				if !reflect.DeepEqual(subtest.expected, txn) {
					t.Errorf("expected: %v, got: %v", subtest.expected, txn)
				}
			case "Invalid line, missing date":
				txn.parseFromLine(subtest.input)
				if !reflect.DeepEqual(subtest.expected, txn) {
					t.Errorf("expected: %v, got: %v", subtest.expected, txn)
				}
			case "Invalid line, missing pkg size":
				txn.parseFromLine(subtest.input)
				if !reflect.DeepEqual(subtest.expected, txn) {
					t.Errorf("expected: %v, got: %v", subtest.expected, txn)
				}
			case "Invalid line, missing carrier":
				txn.parseFromLine(subtest.input)
				if !reflect.DeepEqual(subtest.expected, txn) {
					t.Errorf("expected: %v, got: %v", subtest.expected, txn)
				}
			case "Empty line":
				txn.parseFromLine(subtest.input)
				if !reflect.DeepEqual(subtest.expected, txn) {
					t.Errorf("expected: %v, got: %v", subtest.expected, txn)
				}
			}
		})
	}
}

func TestString(t *testing.T) {
	subtests := []struct {
		name        string
		txn         *Transaction
		expectedStr string
	}{
		{
			name: "Discount applied",
			txn: &Transaction{
				Date:        "2022-02-01",
				PackageSize: "M",
				Carrier:     "DPD",
				Price:       2,
				Discount:    0.3,
			},
			expectedStr: "2022-02-01 M DPD 2.00 0.30",
		},
		{
			name: "Discount not applied",
			txn: &Transaction{
				Date:        "2022-02-01",
				PackageSize: "M",
				Carrier:     "DPD",
				Price:       2,
			},
			expectedStr: "2022-02-01 M DPD 2.00 -",
		},
		{
			name: "Ignored, no date",
			txn: &Transaction{
				PackageSize: "M",
				Carrier:     "DPD",
			},
			expectedStr: "M DPD Ignored",
		},
		{
			name: "Ignored, no pkg size",
			txn: &Transaction{
				Date:    "20222-02-01",
				Carrier: "DPD",
			},
			expectedStr: "20222-02-01 DPD Ignored",
		},
		{
			name: "Ignored, incorrect fields",
			txn: &Transaction{
				Date:        "M",
				PackageSize: "DPD",
			},
			expectedStr: "M DPD Ignored",
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			switch subtest.name {
			case "Discount applied":
				txnStr := subtest.txn.ToString()
				if !reflect.DeepEqual(subtest.expectedStr, txnStr) {
					t.Errorf("expected: %v, got: %v", subtest.expectedStr, txnStr)
				}
			case "Discount not applied":
				txnStr := subtest.txn.ToString()
				if !reflect.DeepEqual(subtest.expectedStr, txnStr) {
					t.Errorf("expected: %v, got: %v", subtest.expectedStr, txnStr)
				}
			case "Ignored, no date":
				txnStr := subtest.txn.ToString()
				if !reflect.DeepEqual(subtest.expectedStr, txnStr) {
					t.Errorf("expected: %v, got: %v", subtest.expectedStr, txnStr)
				}
			case "Ignored, no pkg size":
				txnStr := subtest.txn.ToString()
				if !reflect.DeepEqual(subtest.expectedStr, txnStr) {
					t.Errorf("expected: %v, got: %v", subtest.expectedStr, txnStr)
				}
			case "Ignored, incorrect fields":
				txnStr := subtest.txn.ToString()
				if !reflect.DeepEqual(subtest.expectedStr, txnStr) {
					t.Errorf("expected: %v, got: %v", subtest.expectedStr, txnStr)
				}
			}
		})
	}
}

func TestParseTransactions(t *testing.T) {
	validInput := `2015-02-01 S DPD
				   2015-02-02 L UPS`

	validInputWithEmptyLine := `2015-02-01 S DPD
	
	 							2015-02-02 L UPS`

	validInputWithWhitespace := `  2015-02-01    S    DPD
								2015-02-02   L    UPS`

	validInputEmptyFile := ``

	bufferOverflow := strings.Repeat("x", bufio.MaxScanTokenSize+1)

	subtests := []struct {
		name          string
		input         string
		expectedTxns  []Transaction
		isErrExpected bool
	}{
		{
			name:  "Valid input",
			input: validInput,
			expectedTxns: []Transaction{
				{Date: "2015-02-01", PackageSize: "S", Carrier: "DPD"},
				{Date: "2015-02-02", PackageSize: "L", Carrier: "UPS"},
			},
			isErrExpected: false,
		},
		{
			name:  "Valid input with empty line",
			input: validInputWithEmptyLine,
			expectedTxns: []Transaction{
				{Date: "2015-02-01", PackageSize: "S", Carrier: "DPD"},
				{Date: "2015-02-02", PackageSize: "L", Carrier: "UPS"},
			},
			isErrExpected: false,
		},
		{
			name:  "Valid input with whitespace",
			input: validInputWithWhitespace,
			expectedTxns: []Transaction{
				{Date: "2015-02-01", PackageSize: "S", Carrier: "DPD"},
				{Date: "2015-02-02", PackageSize: "L", Carrier: "UPS"},
			},
			isErrExpected: false,
		},
		{
			name:          "Valid input empty file",
			input:         validInputEmptyFile,
			expectedTxns:  nil,
			isErrExpected: false,
		},
		{
			name:          "Line too long",
			input:         bufferOverflow,
			expectedTxns:  nil,
			isErrExpected: true,
		},
		{
			name:          "File not found",
			input:         "",
			expectedTxns:  nil,
			isErrExpected: true,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			tempFile, err := os.CreateTemp("", "input-*.txt")
			if err != nil {
				t.Fatalf("failed to create temp .txt file: %v", err)
			}
			defer os.Remove(tempFile.Name())

			if _, err := tempFile.WriteString(subtest.input); err != nil {
				t.Fatalf("failed to write to temp .txt file: %v", err)
			}
			if err := tempFile.Close(); err != nil {
				t.Fatalf("failed to close temp .txt file: %v", err)
			}

			switch subtest.name {
			case "Valid input":
				txns, err := Parse(tempFile.Name())
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			case "Valid input with empty line":
				txns, err := Parse(tempFile.Name())
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			case "Valid input with whitespace":
				txns, err := Parse(tempFile.Name())
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			case "Valid input empty file":
				txns, err := Parse(tempFile.Name())
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			case "Line too long":
				txns, err := Parse(tempFile.Name())
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			case "File not found":
				txns, err := Parse("non-existant.txt")
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			}
		})
	}
}
