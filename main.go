package main

import (
	"fmt"
	"log"

	"github.com/aisng/dc-calc-go/calculator"
	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/discount"
	"github.com/aisng/dc-calc-go/transaction"
	"github.com/aisng/dc-calc-go/utils"
)

func main() {
	carriers, err := carrier.FromJson("carriers.json")
	if err != nil {
		log.Fatalf("error parsing carriers: %v", err)
	}

	txns, err := transaction.Parse("input.txt")
	if err != nil {
		log.Fatalf("error parsing transactions: %v", err)
	}

	discounts := discount.CreateDiscounts()
	currentState := discount.NewDiscountState()
	calculator := calculator.New(discounts, currentState)

	for _, txn := range txns {
		if utils.IsDateValid(txn.Date) {
			txn.GetPrice(carriers)
		}
		amount, err := calculator.Start(txn, carriers)
		if err != nil {
			log.Println(err)
			// continue
		}
		txn.ApplyDiscount(amount)
		fmt.Println(txn.ToString())
		// fmt.Println(txn)
	}
}
