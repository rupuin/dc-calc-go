package main

import (
	"flag"
	"log"

	"github.com/rupuin/dc-calc-go/app"
)

// All the rules are implemented in 'discount' package.
// Rules #1 and #2 are found in .go files with corresponding discount name.
// Rule #3 is implemented in 'tracker.go'
//
// 'go test ./...' runs the unit tests. Flag '-cover' can be added to see the % of statement coverage.
//
// 'go run .' executes the app. Use 'go run . -h' to display the details on the args required to specify file paths.
// 'go build' compiles the app into an executable.
func main() {
	carriersFile := flag.String("carriers", "carriers.json", "Path to the .json file with carrier data")
	inputFile := flag.String("transactions", "input.txt", "Path to the .txt file with transaction data")

	flag.Parse()

	err := app.Run(*carriersFile, *inputFile)
	if err != nil {
		log.Fatal(err)
	}
}
