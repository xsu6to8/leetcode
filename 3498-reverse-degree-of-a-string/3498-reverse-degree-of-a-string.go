func reverseDegree(s string) int {
    sum := 0

    for i, c := range s {
        sum += (i+1)*(int('z'-c)+1)
    }

    return sum
}