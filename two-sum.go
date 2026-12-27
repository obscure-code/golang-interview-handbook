package main

import "fmt"
import "slices"

func main() {
	test([]int{2,7,11,15}, 9, []int{0, 1});
	test([]int{67,3,4,100,19}, 167, []int{0, 3});
	test([]int{15,15,15,33}, 30, []int{0, 1});	
	test([]int{}, 10, nil);
}

func twoSum(nums []int, target int) []int {
    seen := make(map[int]int, len(nums))

    for i, num := range nums {
        if j, ok := seen[target-num]; ok {
            return []int{j, i}
        }

        seen[num] = i
    }

    return nil
}

func test (nums []int, target int, expected []int) {
	result := twoSum(nums, target)
	fmt.Println(result);

	if slices.Equal(result, expected) {
		fmt.Println("Ok")
	} else {
		fmt.Println("Wrong")
	}
}