package transaction

import (
	"bufio"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestNewTransaction(t *testing.T) {
	txn := NewTransaction()
	txnExpected := &Transaction{}
	if !reflect.DeepEqual(txnExpected, txn) {
		t.Errorf("expected: %v, got: %v", txnExpected, txn)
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
				Message:     MessageIgnored,
			},
		},
		{
			name:  "Invalid line, missing date",
			input: "  M DPD",
			expected: &Transaction{
				Date:        "M",
				PackageSize: "DPD",
				Message:     MessageIgnored,
			},
		},
		{
			name:  "Invalid line, missing pkg size",
			input: "2022-08-04 DPD",
			expected: &Transaction{
				Date:        "2022-08-04",
				PackageSize: "DPD",
				Message:     MessageIgnored,
			},
		},
		{
			name:  "Invalid line, missing carrier",
			input: "2022-08-04 L",
			expected: &Transaction{
				Date:        "2022-08-04",
				PackageSize: "L",
				Message:     MessageIgnored,
			},
		},
		{
			name:  "Empty line", // will not be passed to parseFromLine
			input: "",
			expected: &Transaction{
				Message: MessageIgnored,
			},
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

func TestIgnore(t *testing.T) {
	txn := NewTransaction()
	txn.Ignore()
	txnExpected := &Transaction{
		Message: MessageIgnored,
	}
	if !reflect.DeepEqual(txnExpected, txn) {
		t.Errorf("expected: %v, got: %v", txnExpected, txn)
	}
}

func TestIsDateValid(t *testing.T) {
	subtests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "Valid date",
			input:    "2022-08-04",
			expected: true,
		},
		{
			name:     "Invalid date",
			input:    "2022-008-04",
			expected: false,
		},
		{
			name:     "Missing date",
			input:    "",
			expected: false,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			txn := NewTransaction()

			switch subtest.name {
			case "Valid date":
				txn.Date = subtest.input
				if !reflect.DeepEqual(subtest.expected, txn.isDateValid()) {
					t.Errorf("expected: %v, got: %v", subtest.expected, txn.isDateValid())
				}
			case "Invalid date":
				txn.Date = subtest.input
				if !reflect.DeepEqual(subtest.expected, txn.isDateValid()) {
					t.Errorf("expected: %v, got: %v", subtest.expected, txn.isDateValid())
				}
			case "Missing date":
				txn.Date = subtest.input
				if !reflect.DeepEqual(subtest.expected, txn.isDateValid()) {
					t.Errorf("expected: %v, got: %v", subtest.expected, txn.isDateValid())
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
				Message:     MessageIgnored,
			},
			expectedStr: "M DPD Ignored",
		},
		{
			name: "Ignored, no pkg size",
			txn: &Transaction{
				Date:    "20222-02-01",
				Carrier: "DPD",
				Message: MessageIgnored,
			},
			expectedStr: "20222-02-01 DPD Ignored",
		},
		{
			name: "Ignored, incorrect fields",
			txn: &Transaction{
				Date:        "M",
				PackageSize: "DPD",
				Message:     MessageIgnored,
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
				txns, err := ParseTransactions(tempFile.Name())
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			case "Valid input with empty line":
				txns, err := ParseTransactions(tempFile.Name())
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			case "Valid input with whitespace":
				txns, err := ParseTransactions(tempFile.Name())
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			case "Valid input empty file":
				txns, err := ParseTransactions(tempFile.Name())
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			case "Line too long":
				txns, err := ParseTransactions(tempFile.Name())
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
				if !reflect.DeepEqual(subtest.expectedTxns, txns) {
					t.Errorf("expected: %v, got: %v", subtest.expectedTxns, txns)
				}
			case "File not found":
				txns, err := ParseTransactions("non-existant.txt")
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
