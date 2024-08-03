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

	return carriers, nil
}
