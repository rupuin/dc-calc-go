package transaction

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const expectedFieldsLen = 3

type Transaction struct {
	Date        string
	PackageSize string
	Carrier     string
	Message     string
	Price       float32
	Discount    float32
}

func NewTransaction() *Transaction {
	return &Transaction{}
}

func (t *Transaction) parseFromLine(line string) {
	fields := strings.Fields(line)

	fieldsLen := len(fields)

	// add empty str instead of missing field in line
	if fieldsLen < expectedFieldsLen {
		fieldsLenDiff := expectedFieldsLen - fieldsLen
		for i := 0; i <= fieldsLenDiff; i++ {
			fields = append(fields, "")
		}
	}

	t.Date = fields[0]
	t.PackageSize = fields[1]
	t.Carrier = fields[2]
	t.Message = ""
	t.Price = 0
	t.Discount = 0

	for _, field := range fields {
		if field == "" {
			t.Ignore()
		}
	}
}

func (t *Transaction) Ignore() {
	t.Message = "Ignored"
}

// Custom string representation of Transaction struct
func (t *Transaction) String() string {
	var stringParts []string

	if t.Date != "" {
		stringParts = append(stringParts, t.Date)
	}

	if t.PackageSize != "" {
		stringParts = append(stringParts, t.PackageSize)
	}

	if t.Carrier != "" {
		stringParts = append(stringParts, t.Carrier)
	}

	if t.Message != "" {
		stringParts = append(stringParts, t.Message)
	}

	if t.Price != 0 {
		stringParts = append(stringParts, fmt.Sprintf("%.2f", t.Price))
	}

	if t.Discount != 0 {
		stringParts = append(stringParts, fmt.Sprintf("%.2f", t.Discount))
	}
	if t.Discount == 0 && t.Message == "" {
		stringParts = append(stringParts, "-")
	}

	return strings.Join(stringParts, " ")
}

func ParseTransactions(filepath string) ([]Transaction, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	var result []Transaction
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		txn := NewTransaction()
		txn.parseFromLine(line)
		result = append(result, *txn)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}
	return result, nil
}

// func parseTransactionFromLine(line string) *Transaction {
// 	fields := strings.Fields(line)

// 	fieldsLen := len(fields)

// 	if fieldsLen < maxFieldsLen {
// 		fieldsLenDiff := maxFieldsLen - fieldsLen
// 		for i := 0; i <= fieldsLenDiff; i++ {
// 			fields = append(fields, "")
// 		}
// 	}

// 	txn := NewTransaction(fields[0], fields[1], fields[2], "", 0, 0)

// 	for _, field := range fields {
// 		if field == "" {
// 			txn.Message = "Ignored"
// 		}
// 	}

// 	return txn
// }
