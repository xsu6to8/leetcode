type KthLargest struct {
    k int
    nums []int
}


func Constructor(k int, nums []int) KthLargest {
    return KthLargest{
        k: k,
        nums: nums,
    }
}


func (this *KthLargest) Add(val int) int {
    this.nums = append(this.nums, val)
    slices.Sort(this.nums)
    slices.Reverse(this.nums)

    return this.nums[this.k - 1]
}


/**
 * Your KthLargest object will be instantiated and called as such:
 * obj := Constructor(k, nums);
 * param_1 := obj.Add(val);
 */