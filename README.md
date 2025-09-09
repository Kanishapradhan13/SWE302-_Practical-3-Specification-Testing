# Module Practical 3: Software Testing Analysis

## Equivalence Partitioning Analysis

### Weight Partitions

I identified 4 distinct partitions for the `weight` parameter based on the specification:

- **P1 (Invalid - Too Low)**: `weight ≤ 0`
  - **Why**: The specification states weight must be "greater than 0"
  - **Representative values**: -5, 0
  - **Expected behavior**: Should return "invalid weight" error

- **P2 (Valid - Standard Package)**: `0 < weight ≤ 10`
  - **Why**: These weights are valid and fall into the "Standard" tier with no surcharge
  - **Representative values**: 5, 8, 10
  - **Expected behavior**: Calculate using base fee only

- **P3 (Valid - Heavy Package)**: `10 < weight ≤ 50`
  - **Why**: These weights are valid but exceed 10kg, triggering the $7.50 surcharge
  - **Representative values**: 15, 25, 30, 50
  - **Expected behavior**: Calculate using base fee + $7.50 surcharge

- **P4 (Invalid - Too High)**: `weight > 50`
  - **Why**: The specification limits weight to "no more than 50 kg"
  - **Representative values**: 51, 100
  - **Expected behavior**: Should return "invalid weight" error

### Zone Partitions

I identified 2 partitions for the `zone` parameter:

- **P5 (Valid Zones)**: `{"Domestic", "International", "Express"}`
  - **Why**: These are the exact three strings specified as valid
  - **Expected behavior**: Each triggers different base fee calculation

- **P6 (Invalid Zones)**: Any other string value
  - **Why**: The specification explicitly lists only three valid zones
  - **Representative values**: "Local", "", "domestic" (case-sensitive)
  - **Expected behavior**: Should return "invalid zone" error

### Insurance Partitions

I identified 2 partitions for the `insured` boolean parameter:

- **P7 (Insured)**: `insured = true`
  - **Why**: Triggers the 1.5% insurance calculation
  - **Expected behavior**: Add 1.5% of (base fee + surcharge) to total

- **P8 (Not Insured)**: `insured = false`
  - **Why**: No insurance cost added
  - **Expected behavior**: Total = base fee + surcharge only

## Boundary Value Analysis

### Why BVA is Critical

Boundary Value Analysis targets the edges between partitions because:
1. **Off-by-one errors** are extremely common in conditional logic
2. **Floating-point precision** issues often appear at boundaries
3. **Edge cases** are frequently overlooked during implementation

### Weight Boundaries Identified

1. **Lower Boundary (around 0)**:
   - **0.0** (last invalid value) → should error
   - **0.1** (first valid value) → should succeed as Standard package
   - **Reasoning**: Tests the `weight > 0` condition precisely

2. **Mid Boundary (around 10)**:
   - **10.0** (last Standard package weight) → no surcharge
   - **10.1** (first Heavy package weight) → $7.50 surcharge
   - **Reasoning**: Tests the `weight > 10` condition for surcharge logic

3. **Upper Boundary (around 50)**:
   - **50.0** (last valid weight) → should succeed as Heavy package
   - **50.1** (first invalid weight) → should error
   - **Reasoning**: Tests the `weight ≤ 50` condition precisely

### Why These Boundaries Matter

- **Business Risk**: A bug at 50.1kg could mean accepting invalid orders
- **Revenue Risk**: A bug at 10.1kg could mean losing $7.50 surcharge per package
- **User Experience**: A bug at 0.1kg could mean rejecting valid orders

## Test Strategy Summary

My test suite uses **38 test cases** that systematically cover:

1. **All equivalence partitions** - ensuring each type of input is tested
2. **All boundary values** - catching off-by-one and edge case bugs  
3. **Realistic combinations** - testing how multiple inputs interact
4. **Error conditions** - verifying proper error handling
5. **Calculation accuracy** - using precise expected values with floating-point tolerance

This approach ensures comprehensive coverage without redundant tests, following the principle that **if one value in a partition works, all values in that partition should work the same way**.


![alt text](<Screenshot from 2025-09-09 14-11-01.png>)
