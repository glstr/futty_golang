const hello: string = "hello";
console.log(hello);

function twoSum(nums: number[], target: number): number[] {
    let result: number[] = [0, 1] 
    for (let i: number = 0; i < nums.length; i++) {
        for (let j: number = i + 1; j < nums.length; j++) {
            if (nums[i] + nums[j] == target) {
                result[0] = i
                result[1] = j
            }
        }
    }
    return result
}
    