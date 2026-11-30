package main

import "math/big"

type state struct {
	length int
	count  *big.Int
}

func totalLongest(states []state) int {
	best := 0
	count := new(big.Int)
	for _, s := range states {
		if s.length > best {
			best = s.length
			count.Set(s.count)
		} else if s.length == best {
			count.Add(count, s.count)
		}
	}
	return int(count.Int64())
}
