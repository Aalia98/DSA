// https://leetcode.com/problems/best-time-to-buy-and-sell-stock/description/

func maxProfit(prices []int) int {
    if len(prices) == 0 {
        return 0
    }

    minPrice := prices[0]
    profit := 0

    for i := 1; i < len(prices); i++ {
        if prices[i] < minPrice {
            minPrice = prices[i]
        }

        currentProfit := prices[i] - minPrice

        if currentProfit > profit {
            profit = currentProfit
        }
    }

    return profit

    // maxi := 0
    // i := 0
    // j := i+1
    
    // for j < len(prices) {
    //     if prices[j]-prices[i] > maxi {
    //         maxi = prices[j]-prices[i]
    //     }
    //     if prices[j]-prices[i] < 0 {
    //         i++
    //         j = i
    //     }
    //     j++
    // }
    // return maxi
}