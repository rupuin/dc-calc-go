package discount

func CreateDiscounts() []Discount {
	return []Discount{
		NewCheapestPackage("S"),
		NewMonthlyCarrier("LP", "L", 3),
	}
}
