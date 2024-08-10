package discount

import (
	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
	"github.com/aisng/dc-calc-go/utils"
)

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

func (d *MonthlyCarrier) IsApplicable(t transaction.Transaction) bool {
	return t.Carrier == d.Code && t.PackageSize == d.PackageSize
}

func (d *MonthlyCarrier) Apply(t transaction.Transaction, _ []carrier.Carrier) (float64, error) {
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
