package discount

import (
	"fmt"
	"time"

	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
)

const (
	MaxMonthlyDiscount = 10
)

type Calculator struct {
	Carriers            []carrier.Carrier
	Discounts           []Discount
	DiscountAmount      float32
	AccumulatedDiscount float32
	RemainingDiscount   float32
	CurrentMonth        int
}

func NewCalculator(carriers []carrier.Carrier, discounts []Discount) *Calculator {
	return &Calculator{
		Carriers:            carriers,
		Discounts:           discounts,
		DiscountAmount:      0,
		AccumulatedDiscount: 0,
		RemainingDiscount:   MaxMonthlyDiscount,
		CurrentMonth:        0,
	}
}

func (c *Calculator) Calculate(txn transaction.Transaction) (float32, error) {
	if txn.Message == transaction.MessageIgnored {
		return 0, nil
	}

	c.DiscountAmount = 0

	txnMonthStr, err := time.Parse(transaction.DateFormat, txn.Date)
	if err != nil {
		return 0, fmt.Errorf("error parsing month from transaction date: %v", err)
	}

	txnMonth := int(txnMonthStr.Month())
	for _, discount := range c.Discounts {
		// rule #1

		if discount.IsApplicable(txn.Carrier, txn.PackageSize, txnMonth) {
			c.DiscountAmount = txn.Price
		}
	}

	c.AccumulatedDiscount += c.DiscountAmount

	return c.DiscountAmount, nil
}
