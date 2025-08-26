package events

import "testing"
func TestValidateTitle(t *testing.T) {
	// title length must be from 2 to 10 symbols
	// can contain only sybmols a-zA-Z0-9
	input := "MyEvent1";
	result := ValidateTitle(input)
	if result == false {
		t.Errorf("Expected true, got %v", result)
	}
}