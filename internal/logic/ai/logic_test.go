package ai

import (
	"fmt"
	"testing"
)

func TestCalculateConsumptionAmount(t *testing.T) {
	wordCount := int64(15222)
	amount := calculateConsumptionAmount(wordCount)
	fmt.Println("amount: => ", amount)
	if amount != 76.11 {
		t.Errorf("calculateConsumptionAmount(%d) = %f; expected 76.11", wordCount, amount)
	}
	amount = calculateConsumptionAmount(15200)
	fmt.Println("amount: => ", amount)
	if amount != 76.00 {
		t.Errorf("calculateConsumptionAmount(%d) = %f; expected 76.00", 15200, amount)
	}
	amount = calculateConsumptionAmount(0)
	fmt.Println("amount: => ", amount)
	if amount != 0 {
		t.Errorf("calculateConsumptionAmount(%d) = %f; expected 0", 0, amount)
	}
}
