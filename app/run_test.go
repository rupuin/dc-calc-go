package app

import (
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	subtests := []struct {
		name             string
		carriersFilepath string
		txnsFilepath     string
		errorMsg         string
	}{
		{
			name:             "Carriers and Transactions files found",
			carriersFilepath: "../carriers.json",
			txnsFilepath:     "../input.txt",
			errorMsg:         "",
		},
		{
			name:             "Carriers file not found",
			carriersFilepath: "../carriers-not-found.json",
			txnsFilepath:     "../input.txt",
			errorMsg:         "error parsing carriers",
		},
		{
			name:             "Transactions file not found",
			carriersFilepath: "../carriers.json",
			txnsFilepath:     "../input-not-found.txt",
			errorMsg:         "error parsing transactions",
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			err := Run(subtest.carriersFilepath, subtest.txnsFilepath)
			switch subtest.name {
			case "Carriers and Transactions files found":
				if err != nil {
					t.Errorf("expected no error, got: %v", err)
				}
			case "Carriers file not found":
				if !strings.Contains(err.Error(), subtest.errorMsg) {
					t.Errorf("expected error msg to contain: %v, got: %v", subtest.errorMsg, err)
				}
			case "Transactions file not found":
				if !strings.Contains(err.Error(), subtest.errorMsg) {
					t.Errorf("expected error msg to contain: %v, got: %v", subtest.errorMsg, err)
				}

			}

		})
	}
}
