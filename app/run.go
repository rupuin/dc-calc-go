package app

import (
	"fmt"
	"log"

	"github.com/rupuin/dc-calc-go/calculator"
	"github.com/rupuin/dc-calc-go/carrier"
	"github.com/rupuin/dc-calc-go/discount"
	"github.com/rupuin/dc-calc-go/transaction"
	"github.com/rupuin/dc-calc-go/utils"
)

func Run(carriersFilepath, transactionsFilepath string) error {
	carriers, err := carrier.FromJson(carriersFilepath)
	if err != nil {
		return fmt.Errorf("error parsing carriers: %v", err)
	}

	txns, err := transaction.FromTxt(transactionsFilepath)
	if err != nil {
		return fmt.Errorf("error parsing transactions: %v", err)
	}

	discounts := discount.CreateDiscounts()
	limitTracker := discount.NewTracker()
	calculator := calculator.New(discounts, limitTracker)

	for _, txn := range txns {
		if utils.IsDateValid(txn.Date) {
			txn.GetPrice(carriers)
		}

		amount, err := calculator.Start(txn, carriers)
		if err != nil {
			log.Println(err)
		}

		txn.ApplyDiscount(amount)
		fmt.Println(txn.ToString())
	}
	return nil
}
