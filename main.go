package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/discount"
	"github.com/aisng/dc-calc-go/transaction"
)

func main() {
	carriers, err := carrier.ParseAll("carriers.json")
	if err != nil {
		log.Fatalf("error parsing carriers: %v", err)
	}

	txns, err := transaction.Parse("input.txt")
	if err != nil {
		log.Fatalf("error parsing transactions: %v", err)
	}

	matchedTxns := matchTxnWithCarrier(txns, carriers)
	discounts := discount.CreateDiscounts()
	state := discount.NewDiscountState()

	calculator := discount.NewCalculator(discounts, state)

	for _, mTxn := range matchedTxns {
		amount, err := calculator.Start(mTxn, carriers)
		if err != nil {
			fmt.Println(err)
			continue
		}
		mTxn.ApplyDiscount(amount)
		// fmt.Println(mTxn)
		fmt.Println(mTxn.ToString())

		// fmt.Printf("%s | accu %f\n", mTxn.ToString(), state.Accumulated)

	}

	// for _, matchedTxn := range matchedTxns {
	// 	discountAmount, err := calc.Calculate(matchedTxn)
	// 	if err != nil {
	// 		log.Println(err)
	// 	}
	// 	matchedTxn.ApplyDiscount(discountAmount)
	// 	fmt.Println(matchedTxn.ToString())
	// 	// fmt.Println(matchedTxn)
	// }

}

func matchTxnWithCarrier(txns []transaction.Transaction, carriers []carrier.Carrier) []transaction.Transaction {
	// set-like map to store available carriers
	availableCarriers := make(map[string]struct{})
	for _, carrier := range carriers {
		availableCarriers[carrier.Code] = struct{}{}
	}

	for i := range txns {
		txn := &txns[i]

		if txn.Message != "" {
			continue
		}

		if _, found := availableCarriers[txn.Carrier]; !found {
			txn.Ignore()
			continue
		}

		for i := range carriers {
			if strings.EqualFold(txn.Carrier, carriers[i].Code) {
				price, found := carriers[i].Pricing[strings.ToUpper(txn.PackageSize)]
				if !found {
					txn.Ignore()
					continue
				}
				txn.Price = price
			}
		}
	}
	return txns
}
