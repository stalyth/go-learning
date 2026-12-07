package main
import (
	"fmt"
	"strings"
)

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

// 有效的括号
func isValid(s string) bool {
	stack := []rune{}

	for _, ch := range s {
		switch ch {
		case '(', '[', '{':
			// 左括号入栈
			stack = append(stack, ch)

		case ')', ']', '}':
			// 没有左括号可以匹配
			if len(stack) == 0 {
				return false
			}

			// 取出栈顶的左括号
			top := stack[len(stack)-1]

			// 判断是否是对应的一对
			if (ch == ')' && top != '(') ||
				(ch == ']' && top != '[') ||
				(ch == '}' && top != '{') {
				return false
			}

			// 匹配成功，弹出栈顶
			stack = stack[:len(stack)-1]
		}
	}

	// 栈为空才表示所有左括号都已匹配
	return len(stack) == 0
}


func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	// 先把第一个字符串作为前缀
	prefix := strs[0]

	for _, str := range strs[1:] {
		// 如果当前字符串不是以 prefix 开头，就不断缩短 prefix
		for !strings.HasPrefix(str, prefix) {
			prefix = prefix[:len(prefix)-1]

			if prefix == "" {
				return ""
			}
		}
	}

	return prefix

}

func main() {
	nums := []int{2, 2, 1}
	fmt.Println(singleNumber(nums)) // 输出：1
	fmt.Println(isPalindrome(123321)) 
}
