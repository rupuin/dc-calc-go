package main

import (
	"log"

	"github.com/aisng/dc-calc-go/app"
)

func main() {
	err := app.Run("carrisers.json", "input.txt")
	if err != nil {
		log.Fatal(err)
	}
}
