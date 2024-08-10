package utils

import (
	"fmt"
	"time"
)

const DateFormat = "2006-01-02"

func GetMonthFromDateString(dateStr string) (int, error) {
	monthStr, err := time.Parse("2006-01-02", dateStr)

	if err != nil {
		return 0, fmt.Errorf("error parsing month from date string: %v", err)
	}
	return int(monthStr.Month()), nil
}

func IsDateValid(dateStr string) bool {
	_, err := time.Parse(DateFormat, dateStr)
	return err == nil
}
