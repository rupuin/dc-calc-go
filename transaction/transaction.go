package transaction

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/aisng/dc-calc-go/carrier"
)

const (
	ExpectedFieldsInLine = 3
	MessageIgnored       = "Ignored"
	DateFormat           = "2006-01-02"
)

type Transaction struct {
	Date        string
	PackageSize string
	Carrier     string
	Message     string
	Price       float64
	Discount    float64
}

func NewTransaction() *Transaction {
	return &Transaction{}
}

func (t *Transaction) ApplyDiscount(amount float64) {
	if t.Message != MessageIgnored {
		t.Price -= amount
		t.Discount = amount
	}
}

func (t *Transaction) parseFromLine(line string) {
	fields := strings.Fields(line)

	fieldsLen := len(fields)

	// add empty str instead of missing field from line
	if fieldsLen < ExpectedFieldsInLine {
		fieldsLenDiff := ExpectedFieldsInLine - fieldsLen
		for i := 0; i <= fieldsLenDiff; i++ {
			fields = append(fields, "")
		}
	}
	t.Date = fields[0]
	t.PackageSize = strings.ToUpper(fields[1])
	t.Carrier = strings.ToUpper(fields[2])

	if !t.isDateValid() {
		t.Ignore()
	}

	for _, field := range fields {
		if field == "" {
			t.Ignore()
		}
	}
}

func (t *Transaction) Ignore() {
	t.Message = MessageIgnored
}

func (t *Transaction) isDateValid() bool {
	_, err := time.Parse(DateFormat, t.Date)
	return err == nil
}

// Custom string representation of Transaction struct
func (t *Transaction) ToString() string {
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

	if t.Price >= 0 && t.Message == "" {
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

func Parse(filepath string) ([]Transaction, error) {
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

func (t *Transaction) GetPrice(carriers []carrier.Carrier) {
	for i := range carriers {
		if strings.EqualFold(t.Carrier, carriers[i].Code) {
			price, found := carriers[i].Pricing[strings.ToUpper(t.PackageSize)]
			if !found {
				t.Price = 0
				continue
			}
			t.Price = price
		}
	}
}
