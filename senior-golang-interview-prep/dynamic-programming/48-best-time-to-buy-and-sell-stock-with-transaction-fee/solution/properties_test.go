package main

import "testing"

func stockOracle(prices []int, cap, fee, cooldown int) int {
	best := 0
	// Enumerate days on which an action occurs; actions alternate buy/sell.
	for mask := 0; mask < (1 << len(prices)); mask++ {
		holding, valid := false, true
		balance, sales, lastSale := 0, 0, -2
		for day, price := range prices {
			if mask&(1<<day) == 0 {
				continue
			}
			if !holding {
				if day <= lastSale+cooldown {
					valid = false
					break
				}
				balance -= price
				holding = true
			} else {
				balance += price - fee
				holding = false
				sales++
				lastSale = day
			}
		}
		if valid && !holding && sales <= cap && balance > best {
			best = balance
		}
	}
	return best
}

func TestExhaustiveSmallSchedules(t *testing.T) {
	for n := 0; n <= 5; n++ {
		combinations := 1
		for i := 0; i < n; i++ {
			combinations *= 3
		}
		for encoded := 0; encoded < combinations; encoded++ {
			prices := make([]int, n)
			value := encoded
			for i := range prices {
				prices[i] = value % 3
				value /= 3
			}
			for fee := 0; fee <= 2; fee++ {
				want := stockOracle(prices, n, fee, 0)
				for _, fn := range []func([]int, int) int{solveRecursive, solveMemo, solveTabulated, solveOptimized} {
					if got := fn(prices, fee); got != want {
						t.Fatalf("prices=%v: got %d, want %d", prices, got, want)
					}
				}
			}
		}
	}
}
