// shipping_test.go
package main

import (
	"math"
	"strings"
	"testing"
)

func TestCalculateShippingFee_V2(t *testing.T) {
	testCases := []struct {
		name        string
		weight      float64
		zone        string
		insured     bool
		expectedFee float64
		expectError bool
		errorText   string
	}{
		// ===== INVALID WEIGHT TESTS (P1 & P4) =====
		{"P1: Weight too low (negative)", -5.0, "Domestic", false, 0, true, "invalid weight"},
		{"P1: Weight exactly zero", 0.0, "International", true, 0, true, "invalid weight"},
		{"P4: Weight too high", 51.0, "Express", false, 0, true, "invalid weight"},
		{"P4: Weight way too high", 100.0, "Domestic", true, 0, true, "invalid weight"},

		// ===== INVALID ZONE TESTS (P6) =====
		{"P6: Invalid zone - empty", 10.0, "", false, 0, true, "invalid zone"},
		{"P6: Invalid zone - Local", 15.0, "Local", true, 0, true, "invalid zone"},
		{"P6: Invalid zone - lowercase", 20.0, "domestic", false, 0, true, "invalid zone"},

		// ===== BOUNDARY VALUE TESTS =====
		// Lower boundary (around 0)
		{"BVA: Just above zero", 0.1, "Domestic", false, 5.0, false, ""},
		
		// Mid boundary (around 10) - Standard vs Heavy transition
		{"BVA: Exactly 10kg (Standard)", 10.0, "International", false, 20.0, false, ""}, // 20 base + 0 surcharge
		{"BVA: Just above 10kg (Heavy)", 10.1, "International", false, 27.5, false, ""}, // 20 base + 7.5 surcharge
		
		// Upper boundary (around 50)
		{"BVA: Exactly 50kg (Heavy)", 50.0, "Express", false, 37.5, false, ""}, // 30 base + 7.5 surcharge
		{"BVA: Just above 50kg (Invalid)", 50.1, "Express", false, 0, true, "invalid weight"},

		// ===== STANDARD PACKAGE TESTS (P2: 0 < weight ≤ 10) =====
		{"P2+P5+P8: Standard Domestic, no insurance", 5.0, "Domestic", false, 5.0, false, ""},
		{"P2+P5+P7: Standard Domestic, with insurance", 5.0, "Domestic", true, 5.075, false, ""}, // 5.0 + (5.0 * 0.015)
		{"P2+P5+P8: Standard International, no insurance", 8.0, "International", false, 20.0, false, ""},
		{"P2+P5+P7: Standard International, with insurance", 8.0, "International", true, 20.3, false, ""}, // 20.0 + (20.0 * 0.015)
		{"P2+P5+P8: Standard Express, no insurance", 10.0, "Express", false, 30.0, false, ""},
		{"P2+P5+P7: Standard Express, with insurance", 10.0, "Express", true, 30.45, false, ""}, // 30.0 + (30.0 * 0.015)

		// ===== HEAVY PACKAGE TESTS (P3: 10 < weight ≤ 50) =====
		{"P3+P5+P8: Heavy Domestic, no insurance", 20.0, "Domestic", false, 12.5, false, ""}, // 5.0 base + 7.5 surcharge
		{"P3+P5+P7: Heavy Domestic, with insurance", 20.0, "Domestic", true, 12.6875, false, ""}, // 12.5 + (12.5 * 0.015)
		{"P3+P5+P8: Heavy International, no insurance", 25.0, "International", false, 27.5, false, ""}, // 20.0 base + 7.5 surcharge
		{"P3+P5+P7: Heavy International, with insurance", 25.0, "International", true, 27.9125, false, ""}, // 27.5 + (27.5 * 0.015)
		{"P3+P5+P8: Heavy Express, no insurance", 30.0, "Express", false, 37.5, false, ""}, // 30.0 base + 7.5 surcharge
		{"P3+P5+P7: Heavy Express, with insurance", 30.0, "Express", true, 38.0625, false, ""}, // 37.5 + (37.5 * 0.015)

		// ===== EDGE CASE COMBINATIONS =====
		{"Edge: Minimum heavy weight", 10.1, "Domestic", false, 12.5, false, ""}, // Just into heavy category
		{"Edge: Maximum weight", 50.0, "Domestic", true, 12.6875, false, ""}, // Heaviest possible package with insurance
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fee, err := CalculateShippingFee(tc.weight, tc.zone, tc.insured)

			// Check error expectations
			if tc.expectError {
				if err == nil {
					t.Fatalf("Expected error, but got nil")
				}
				if tc.errorText != "" && !strings.Contains(err.Error(), tc.errorText) {
					t.Fatalf("Expected error containing '%s', but got '%s'", tc.errorText, err.Error())
				}
				return // Don't check fee if we expected an error
			}

			// Check that we didn't get an unexpected error
			if err != nil {
				t.Fatalf("Expected no error, but got: %v", err)
			}

			// Check fee calculation (with small tolerance for floating point)
			if math.Abs(fee-tc.expectedFee) > 0.0001 {
				t.Errorf("Expected fee %.4f, but got %.4f", tc.expectedFee, fee)
			}
		})
	}
}