package utils

import (
	"reflect"
	"testing"
)

func TestGetMonthFromDateString(t *testing.T) {
	subtests := []struct {
		name          string
		input         string
		expectedMonth int
		isErrExpected bool
	}{
		{
			name:          "Date string valid",
			input:         "2002-04-01",
			expectedMonth: 4,
			isErrExpected: false,
		},
		{
			name:          "Date string invalid",
			input:         "2002-304-01",
			expectedMonth: 0,
			isErrExpected: true,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			switch subtest.name {
			case "Date string valid":
				result, err := GetMonthFromDateString(subtest.input)
				if !reflect.DeepEqual(subtest.expectedMonth, result) {
					t.Errorf("expected: %v, got: %v", subtest.expectedMonth, result)
				}
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
			case "Date string invalid":
				result, err := GetMonthFromDateString(subtest.input)
				if !reflect.DeepEqual(subtest.expectedMonth, result) {
					t.Errorf("expected: %v, got: %v", subtest.expectedMonth, result)
				}
				if (err != nil) != subtest.isErrExpected {
					t.Errorf("expected no error, got: %v", err)
				}
			}
		})
	}
}

func TestIsDateValid(t *testing.T) {
	subtests := []struct {
		name           string
		input          string
		expectedResult bool
	}{
		{
			name:           "Date valid",
			input:          "2002-04-01",
			expectedResult: true,
		},
		{
			name:           "Date invalid",
			input:          "2002-304-01",
			expectedResult: false,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			switch subtest.name {
			case "Date valid":
				result := IsDateValid(subtest.input)
				if !reflect.DeepEqual(subtest.expectedResult, result) {
					t.Errorf("expected: %v, got: %v", subtest.expectedResult, result)
				}

			case "Date invalid":
				result := IsDateValid(subtest.input)
				if !reflect.DeepEqual(subtest.expectedResult, result) {
					t.Errorf("expected: %v, got: %v", subtest.expectedResult, result)
				}
			}
		})
	}
}
