class Solution {
    
    hasDuplicate(nums) {
        let set = new Set();

        for(let num in nums){
            if(set.has(num)){
                return true;
            }
            set.add(num);
        }

    return false


    }
}
