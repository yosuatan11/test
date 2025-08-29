package main

import "fmt"

func isValid(s string) bool {

	stack := make([]rune, 0)

	pair := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}

	for _, t := range s {
		if _, ok := pair[t]; ok {
			if len(stack) == 0 || stack[len(stack)-1] != pair[t] {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, t)
		}
	}

	return len(stack) == 0
}

func main() {
	fmt.Println(isValid("()"))     // true
	fmt.Println(isValid("()[]{}")) // true
	fmt.Println(isValid("(]"))     // false
	fmt.Println(isValid("([])"))   // true
	fmt.Println(isValid("([)]"))   // false
	fmt.Println(isValid("{[]}"))   //true
	fmt.Println(isValid(""))       // true
	fmt.Println(isValid("((("))    //false
	fmt.Println(isValid(")))"))    //false
	fmt.Println(isValid("([{}])")) //true
}
