package calculator

import (
	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/discount"
	"github.com/aisng/dc-calc-go/transaction"
	"github.com/aisng/dc-calc-go/utils"
)

type Calculator struct {
	Discounts     []discount.Discount
	DiscountState *discount.DiscountState
}

func New(discounts []discount.Discount, state *discount.DiscountState) *Calculator {
	return &Calculator{
		Discounts:     discounts,
		DiscountState: state,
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

	if month != c.DiscountState.CurrentMonth {
		c.DiscountState.SetMonth(month)
		c.DiscountState.ResetAccumulated()
	}

	for _, discount := range c.Discounts {
		if !discount.IsApplicable(t) {
			continue
		}

		amount, err = discount.Apply(t, carriers)
		if err != nil {
			return 0, err
		}
	}

	amount = c.DiscountState.GetRemaining(amount)
	return amount, nil
}
