const hasDuplicate = (nums) => {
    new Set(nums).size < nums.length
}