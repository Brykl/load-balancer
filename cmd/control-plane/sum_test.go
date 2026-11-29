package main

import "testing"


func TestSum(t *testing.T) {
	expected := 20
	actual := Sum(10, 10)
	if actual != expected {
		t.Errorf("Expected %d, got %d", expected, actual)
	}
}