package discount

import (
	"fmt"

	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
)

const (
	MaxMonthlyDiscount float64 = 10
)

type MonthlyState struct {
	AccumulatedDiscount float64
	RemainingDiscount   float64
	CurrentMonth        int
}

func (s *MonthlyState) NewMonthlyState() *MonthlyState {
	return &MonthlyState{}
}

type Calculator struct {
	Discounts    []Discount
	Carriers     []carrier.Carrier
	MonthlyState *MonthlyState
}

func NewCalculator(discounts []Discount, carriers []carrier.Carrier, monthlyState *MonthlyState) *Calculator {
	return &Calculator{
		Discounts:    discounts,
		Carriers:     carriers,
		MonthlyState: monthlyState,
	}
}

func (c *Calculator) Start(t transaction.Transaction) (float64, error) {
	if t.Message == transaction.MessageIgnored {
		return 0, nil
	}

	var amount float64
	var err error
	for _, discount := range c.Discounts {
		if !discount.isApplicable(t) {
			continue
		}
		amount, err = discount.apply(t, c.Carriers)
		if err != nil {
			return 0, err
		}
		// fmt.Println("amount from calc", amount)
	}

	c.MonthlyState.AccumulatedDiscount += amount
	fmt.Println(c.MonthlyState)
	return amount, nil
}
