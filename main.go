package main

import (
	"flag"
	"log"

	"github.com/aisng/dc-calc-go/app"
)

func main() {
	carriersFile := flag.String("carriers", "carriers.json", "Path to the carriers .json file")
	inputFile := flag.String("transactions", "input.txt", "Path to the transactions .txt file")

	flag.Parse()

	err := app.Run(*carriersFile, *inputFile)
	if err != nil {
		log.Fatal(err)
	}
}
