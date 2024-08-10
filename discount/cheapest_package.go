package discount

import (
	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
)

type CheapestPackage struct {
	Size string
}

func NewCheapestPackage(size string) *CheapestPackage {
	return &CheapestPackage{
		Size: size,
	}
}

func (d *CheapestPackage) IsApplicable(t transaction.Transaction) bool {
	return t.PackageSize == d.Size
}

func (d *CheapestPackage) Apply(t transaction.Transaction, carriers []carrier.Carrier) (float64, error) {
	currentLowest := t.Price

	for _, carrier := range carriers {
		if carrier.Pricing[d.Size] < currentLowest {
			currentLowest = carrier.Pricing[d.Size]
		}
	}

	amount := t.Price - currentLowest
	return amount, nil
}
