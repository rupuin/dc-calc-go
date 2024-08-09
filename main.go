package main

import (
	"fmt"
	"log"

	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/discount"
	"github.com/aisng/dc-calc-go/transaction"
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

	// matchedTxns := matchTxnWithCarrier(txns, carriers) // getPricing method instead
	discounts := discount.CreateDiscounts()
	state := discount.NewDiscountState()
	calculator := discount.NewCalculator(discounts, state)

	for _, txn := range txns {
		txn.GetPrice(carriers)
		amount, err := calculator.Start(txn, carriers)
		if err != nil {
			log.Println(err)
			continue
		}
		txn.ApplyDiscount(amount)
		fmt.Println(txn.ToString())
	}
	fmt.Println(carriers)
}

// func matchTxnWithCarrier(txns []transaction.Transaction, carriers []carrier.Carrier) []transaction.Transaction {
// 	// set-like map to store available carriers
// 	availableCarriers := make(map[string]struct{})
// 	for _, carrier := range carriers {
// 		availableCarriers[carrier.Code] = struct{}{}
// 	}

// 	for i := range txns {
// 		txn := &txns[i]

// 		if txn.Message != transaction.MessageIgnored {
// 			continue
// 		}

// 		if _, found := availableCarriers[txn.Carrier]; !found {
// 			txn.Ignore()
// 			continue
// 		}

// 		for i := range carriers {
// 			if strings.EqualFold(txn.Carrier, carriers[i].Code) {
// 				price, found := carriers[i].Pricing[strings.ToUpper(txn.PackageSize)]
// 				if !found {
// 					txn.Ignore()
// 					continue
// 				}
// 				txn.Price = price
// 			}
// 		}
// 	}
// 	return txns
// }
