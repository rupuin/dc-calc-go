package discount

import (
	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
	"github.com/aisng/dc-calc-go/utils"
)

const (
	MaxMonthlyDiscount float64 = 10
)

type DiscountState struct {
	Limit        float64
	Accumulated  float64
	CurrentMonth int
}

func NewDiscountState() *DiscountState {
	return &DiscountState{
		Limit: MaxMonthlyDiscount,
	}
}

func (ds *DiscountState) getRemaining(amount float64) float64 {
	remainingAmount := ds.Limit - ds.Accumulated

	if amount > remainingAmount {
		ds.Accumulated += remainingAmount
		return remainingAmount
	}
	ds.Accumulated += amount
	return amount
}

func (ds *DiscountState) resetAccumulated() {
	ds.Accumulated = 0
}

func (ds *DiscountState) setMonth(month int) {
	ds.CurrentMonth = month
}

type Calculator struct {
	Discounts     []Discount
	Carriers      []carrier.Carrier
	DiscountState *DiscountState
}

func NewCalculator(discounts []Discount, state *DiscountState) *Calculator {
	return &Calculator{
		Discounts:     discounts,
		DiscountState: state,
	}
}

func (c *Calculator) Start(t transaction.Transaction, carriers []carrier.Carrier) (float64, error) {
	if t.Message == transaction.MessageIgnored {
		return 0, nil
	}

	month, err := utils.GetMonthFromDateString(t.Date)
	if err != nil {
		return 0, err
	}

	var amount float64

	if month != c.DiscountState.CurrentMonth {
		c.DiscountState.setMonth(month)
		c.DiscountState.resetAccumulated()
	}

	for _, discount := range c.Discounts {
		if !discount.isApplicable(t) {
			continue
		}

		amount, err = discount.apply(t, carriers)
		if err != nil {
			return 0, err
		}
	}

	amount = c.DiscountState.getRemaining(amount)
	return amount, nil
}
