// shipping.go - Keep ONLY this version
package main

import (
	"errors"
	"fmt"
)

// CalculateShippingFee calculates the fee based on new tiered logic.
func CalculateShippingFee(weight float64, zone string, insured bool) (float64, error) {
	// Weight validation: must be in (0, 50]
	if weight <= 0 || weight > 50 {
		return 0, errors.New("invalid weight")
	}

	// Determine base fee based on zone
	var baseFee float64
	switch zone {
	case "Domestic":
		baseFee = 5.0
	case "International":
		baseFee = 20.0
	case "Express":
		baseFee = 30.0
	default:
		return 0, fmt.Errorf("invalid zone: %s", zone)
	}

	// Add heavy surcharge for packages > 10kg
	var heavySurcharge float64
	if weight > 10 {
		heavySurcharge = 7.50
	}

	// Calculate subtotal
	subTotal := baseFee + heavySurcharge

	// Add insurance if requested (1.5% of subtotal)
	var insuranceCost float64
	if insured {
		insuranceCost = subTotal * 0.015
	}

	// Final total
	finalTotal := subTotal + insuranceCost

	return finalTotal, nil
}