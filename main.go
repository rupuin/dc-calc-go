package main

import (
	"fmt"
	"log"

	"github.com/aisng/dc-calc-go/carrier"
	"github.com/aisng/dc-calc-go/transaction"
)

func main() {
	carriers, err := carrier.ParseCarriers("carriers.json")
	if err != nil {
		log.Fatalf("error parsing carriers: %v", err)
	}

	txns, err := transaction.ParseTransactions("input.txt")
	if err != nil {
		log.Fatalf("error parsing transactions: %v", err)
	}

	matchedTxns := matchTxnWithCarrier(txns, carriers)

	for _, matchedTxn := range matchedTxns {
		fmt.Println(matchedTxn.String())
	}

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
			if txn.Carrier == carriers[i].Code {
				price, found := carriers[i].Pricing[txn.PackageSize]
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
