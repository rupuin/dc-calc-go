package calculator

import (
	"github.com/rupuin/dc-calc-go/carrier"
	"github.com/rupuin/dc-calc-go/discount"
	"github.com/rupuin/dc-calc-go/transaction"
	"github.com/rupuin/dc-calc-go/utils"
)

type Calculator struct {
	Discounts    []discount.Discount
	LimitTracker *discount.Tracker
}

func New(discounts []discount.Discount, tracker *discount.Tracker) *Calculator {
	return &Calculator{
		Discounts:    discounts,
		LimitTracker: tracker,
	}
}

func (c *Calculator) Start(t transaction.Transaction, carriers []carrier.Carrier) (float64, error) {
	if t.Price == 0 {
		return 0, nil
	}

	month, err := utils.GetMonthFromDateString(t.Date)
	if err != nil {
		return 0, err
	}

	var amount float64

	if month != c.LimitTracker.CurrentMonth {
		c.LimitTracker.SetCurrentMonth(month)
		c.LimitTracker.ResetAccumulatedDiscount()
	}

	for _, discount := range c.Discounts {
		if !discount.IsApplicable(t) {
			continue
		}

		amount = discount.Apply(t, carriers)
	}

	amount = c.LimitTracker.GetAvailableDiscount(amount)
	return amount, nil
}
