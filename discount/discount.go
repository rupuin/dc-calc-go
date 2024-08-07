package discount

import (
	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
	"github.com/aisng/dc-calc-go/utils"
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
	month, err := utils.GetMonthFromDateString(t.Date)
	if err != nil {
		return 0, err
	}

	if d.PrevMonthApplied == month {
		return 0, nil
	}

	d.Counter++

	if d.Counter%d.Frequency == 0 {
		d.PrevMonthApplied = month
		amount := t.Price
		d.Counter = 0
		return amount, nil
	}
	return 0, nil
}

func CreateDiscounts() []Discount {
	return []Discount{
		NewCheapestPackage("S"),
		NewMonthlyCarrier("LP", "L", 3),
	}
}
