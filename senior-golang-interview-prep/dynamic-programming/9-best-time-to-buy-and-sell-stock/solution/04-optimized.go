package main

func solveOptimized(prices []int) int {
	if len(prices) == 0 {
		return 0
	}
	lowestPrice := prices[0]
	bestProfit := 0
	for _, price := range prices[1:] {
		profitIfSoldToday := price - lowestPrice
		bestProfit = maxInt(bestProfit, profitIfSoldToday)
		lowestPrice = minInt(lowestPrice, price)
	}
	return bestProfit
}
