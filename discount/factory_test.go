package discount

import (
	"fmt"
	"testing"
)

func TestCreateDiscounts(t *testing.T) {
	discounts := CreateDiscounts()
	typesExpected := []string{"*discount.CheapestPackage", "*discount.MonthlyCarrier"}

	if len(discounts) != len(typesExpected) {
		t.Errorf("expected amount of disocunts: %d, got: %d", len(typesExpected), len(discounts))
	}

	for i, d := range discounts {
		actualType := fmt.Sprintf("%T", d)
		if actualType != typesExpected[i] {
			t.Errorf("expected discount type: %s, got: %s", typesExpected[i], actualType)
		}
	}
}
