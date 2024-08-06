package discount

import (
	"fmt"
	"time"

	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
)

type Discount interface {
	isApplicable(t transaction.Transaction) bool
	apply(t transaction.Transaction, carriers []carrier.Carrier) (float64, error)
}

type CheapestPackage struct {
	Size string
}

func NewCheapestPackage(size string) *CheapestPackage {
	return &CheapestPackage{
		Size: size,
	}
}

func (d *CheapestPackage) isApplicable(t transaction.Transaction) bool {
	return t.PackageSize == d.Size
}

func (d *CheapestPackage) apply(t transaction.Transaction, carriers []carrier.Carrier) (float64, error) {
	currentLowest := t.Price

	for _, carrier := range carriers {
		if carrier.Pricing[d.Size] < currentLowest {
			currentLowest = carrier.Pricing[d.Size]
		}
	}

	amount := t.Price - currentLowest

	return amount, nil
}

type MonthlyCarrier struct {
	Code             string
	PackageSize      string
	Frequency        int
	PrevMonthApplied int
	Counter          int
}

func NewMonthlyCarrier(code, pkgSize string, frequency int) *MonthlyCarrier {
	return &MonthlyCarrier{
		Code:             code,
		PackageSize:      pkgSize,
		Frequency:        frequency,
		PrevMonthApplied: 0,
		Counter:          0,
	}
}

func (d *MonthlyCarrier) isApplicable(t transaction.Transaction) bool {
	return t.Carrier == d.Code && t.PackageSize == d.PackageSize
}

func (d *MonthlyCarrier) apply(t transaction.Transaction, _ []carrier.Carrier) (float64, error) {
	d.Counter++
	monthStr, err := time.Parse(transaction.DateFormat, t.Date)
	if err != nil {
		return 0, fmt.Errorf("date parse error")
	}

	month := int(monthStr.Month())
	var amount float64
	if d.Counter%d.Frequency == 0 && d.PrevMonthApplied != month {
		d.PrevMonthApplied = month
		fmt.Println("APPLIED LP", t.Price)
		amount = t.Price
		return amount, nil
	}
	return 0, fmt.Errorf("cannot apply")
}

func CreateDiscounts() []Discount {
	return []Discount{
		NewCheapestPackage("S"),
		NewMonthlyCarrier("LP", "L", 3),
	}
}
