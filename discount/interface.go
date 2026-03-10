package discount

import (
	"github.com/rupuin/dc-calc-go/carrier"
	"github.com/rupuin/dc-calc-go/transaction"
)

type Discount interface {
	IsApplicable(t transaction.Transaction) bool
	Apply(t transaction.Transaction, carriers []carrier.Carrier) float64
}
