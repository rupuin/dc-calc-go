package carrier

import (
	"encoding/json"
	"fmt"
	"os"
)

type Carrier struct {
	Code    string             `json:"code"`
	Pricing map[string]float32 `json:"pricing"`
}

func ParseCarriers(filepath string) ([]Carrier, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}

	var carriers []Carrier

	err = json.Unmarshal(data, &carriers)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON: %v", err)
	}

	uniqueCarriers := make(map[string]Carrier)

	for _, carrier := range carriers {
		if _, found := uniqueCarriers[carrier.Code]; found {
			return nil, fmt.Errorf("found duplicate carrier: %s", carrier.Code)
		}
		uniqueCarriers[carrier.Code] = carrier
	}

	return carriers, nil
}
