package carrier

import (
	"encoding/json"
	"fmt"
	"os"
)

type Carrier struct {
	Code    string             `json:"code"`
	Pricing map[string]float64 `json:"pricing"`
}

func FromJSON(filepath string) ([]Carrier, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}

	var carriers []Carrier

	err = json.Unmarshal(data, &carriers)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON: %v", err)
	}

	err = checkForDuplicates(carriers)
	if err != nil {
		return nil, err
	}

	return carriers, nil
}

func checkForDuplicates(carriers []Carrier) error {
	uniqueCarriers := make(map[string]Carrier)

	for _, carrier := range carriers {
		if _, found := uniqueCarriers[carrier.Code]; found {
			return fmt.Errorf("found carrier duplicate: %s", carrier.Code)
		}
		uniqueCarriers[carrier.Code] = carrier
	}

	return nil
}
