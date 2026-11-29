func findShortestSubArray(nums []int) int {
    /*
        필요한 것들
        1. nums의 maximum degree(MDgree)
        2. MDgree가 무슨 value(s)인지
        3. 해당 value의 시작 / 끝 인덱스
            -> 추가 고려 : 다수인 경우 더 작은 범위
    */

    startIdx := make(map[int]int)
    lastIdx := make(map[int]int)
    cntEach := make(map[int]int)
    for i, v := range nums {
        if _, ok := cntEach[v]; !ok {
            cntEach[v] = 1
            startIdx[v] = i
            lastIdx[v] = i
        } else {
            cntEach[v]++
            lastIdx[v] = i
        }
    }

    cntMax := 0
    var maxValues []int
    for key, value := range cntEach {
        if value > cntMax {
            maxValues = maxValues[:0]
            maxValues = append(maxValues, key)
            cntMax = value
        } else if value == cntMax {
            maxValues = append(maxValues, key)
        }
    }

    minGap := math.MaxInt
    for _, v := range maxValues {
        currGap := lastIdx[v] - startIdx[v] + 1
        minGap = min(minGap, currGap)
    }

    return minGap
}