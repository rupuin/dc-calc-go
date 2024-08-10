package discount

import (
	"reflect"
	"testing"
)

func TestNewTracker(t *testing.T) {
	tracker := NewTracker()
	trackerExpected := &Tracker{MonthlyLimit: MaxMonthlyDiscount}
	if !reflect.DeepEqual(tracker, trackerExpected) {
		t.Errorf("expected: %v, got: %v", trackerExpected, tracker)
	}
}

func TestGetAvailableDiscount(t *testing.T) {
	subtests := []struct {
		name                string
		initialAccumulated  float64
		input               float64
		expectedAccumulated float64
		expectedResult      float64
	}{
		{
			name:                "Amount < remaining",
			initialAccumulated:  0,
			input:               3.5,
			expectedAccumulated: 3.5,
			expectedResult:      3.5,
		},
		{
			name:                "Amount == remaining",
			initialAccumulated:  5,
			input:               5,
			expectedAccumulated: 10,
			expectedResult:      5,
		},
		{
			name:                "Amount > remaining",
			initialAccumulated:  7,
			input:               5,
			expectedAccumulated: 10,
			expectedResult:      3,
		},
		{
			name:                "No remaining discount",
			initialAccumulated:  10,
			input:               5,
			expectedAccumulated: 10,
			expectedResult:      0,
		},
	}

	for _, subtest := range subtests {
		t.Run(subtest.name, func(t *testing.T) {
			tracker := NewTracker()
			tracker.AccumulatedDiscount = subtest.initialAccumulated

			result := tracker.GetAvailableDiscount(subtest.input)

			if !reflect.DeepEqual(subtest.expectedResult, result) {
				t.Errorf("expected result: %v, got: %v", subtest.expectedResult, result)
			}

			if !reflect.DeepEqual(subtest.expectedAccumulated, tracker.AccumulatedDiscount) {

				t.Errorf("expected accumulated: %v, got: %v", subtest.expectedAccumulated, tracker.AccumulatedDiscount)
			}
		})
	}
}

func TestResetAccumulatedDiscount(t *testing.T) {
	tracker := Tracker{
		AccumulatedDiscount: 87,
	}
	tracker.ResetAccumulatedDiscount()
	expectedAccumulated := 0.0
	if !reflect.DeepEqual(expectedAccumulated, tracker.AccumulatedDiscount) {
		t.Errorf("expected: %v, got: %v", expectedAccumulated, tracker.AccumulatedDiscount)
	}
}

func TestSetCurrentMonth(t *testing.T) {
	tracker := Tracker{}
	tracker.SetCurrentMonth(4)
	expectedMonth := 4
	if !reflect.DeepEqual(expectedMonth, tracker.CurrentMonth) {
		t.Errorf("expected: %v, got: %v", expectedMonth, tracker.CurrentMonth)
	}
}
