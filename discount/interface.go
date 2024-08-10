package discount

import (
	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
)

type Discount interface {
	IsApplicable(t transaction.Transaction) bool
	Apply(t transaction.Transaction, carriers []carrier.Carrier) (float64, error)
}
