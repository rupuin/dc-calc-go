package discount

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
