package main
import "fmt"

func singleNumber(nums []int) int {
    numMap := make(map[int]int)
    for i := 0; i < len(nums); i++ {
        if _, ok := numMap[nums[i]]; ok {           
            numMap[nums[i]] = 2
        } else {
            numMap[nums[i]] = 1
        }
    }

    for key, value := range numMap {
        if value == 1 {
            return key
        }
    }

    return 0
}

// 回文数
func isPalindrome(num int) bool {
	// 负数不是回文；以 0 结尾的正数也不是回文。
	if num < 0 || (num != 0 && num%10 == 0) {
		return false
	}

	reversedHalf := 0

	for num > reversedHalf {
		reversedHalf = reversedHalf*10 + num%10
		num /= 10
	}

	// 偶数位：比较左右两半。
	// 奇数位：去掉 reversedHalf 中间的那一位再比较。

	return num == reversedHalf || num == reversedHalf/10
}

func main() {
	nums := []int{2, 2, 1}
	fmt.Println(singleNumber(nums)) // 输出：1
	fmt.Println(isPalindrome(123321)) 
}
