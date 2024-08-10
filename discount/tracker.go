package discount

const MaxMonthlyDiscount float64 = 10

type Tracker struct {
	MonthlyLimit        float64
	AccumulatedDiscount float64
	CurrentMonth        int
}

func NewTracker() *Tracker {
	return &Tracker{
		MonthlyLimit: MaxMonthlyDiscount,
	}
}

func (t *Tracker) GetAvailableDiscount(amount float64) float64 {
	remainingAmount := t.MonthlyLimit - t.AccumulatedDiscount
	if amount > remainingAmount {
		t.AccumulatedDiscount += remainingAmount
		return remainingAmount
	}
	t.AccumulatedDiscount += amount
	return amount
}

func (t *Tracker) ResetAccumulatedDiscount() {
	t.AccumulatedDiscount = 0
}

func (t *Tracker) SetCurrentMonth(month int) {
	t.CurrentMonth = month
}
