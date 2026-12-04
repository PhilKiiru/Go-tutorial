package main 

import "fmt"

func main () {
	x := 100

	if x > 100 {
		fmt.Println("The number is big!")
		
		if x == 200 {
			fmt.Println("The number is also big!")
		}
	} else if x > 90 {
		fmt.Println("The number is small!")
	} else {
		fmt.Println("The number is smaller!")
	}

}

// conditional statements are used to perform actions based on different conditions.
// can either be true or false
// 1. if statement
// used to execute a code block if a condition is true

// 2. else statement
// used to executre a code block if a condition is false
// Should be written as } else {

// 3. else if statement
// used to execute a code block if the first condition is false and the second condition is true
// if the condition1 and condition2 ar true, only the first condtion is executed.
// test work
/* package main

import "fmt"

func main () {
	y := 46

	if y > 23 {
		fmt.Println("Hello!")
	} else if y < 50 {
		fmt.Println("Hi!")
	} else {
		fmt.Println("Saseni!")
	}
} */

// Nested if statement
// Occurs where an if statement is inside another if statement
// test work
/* package main

import "fmt"

func main () {
	x := 89

	if x < 140 {
		fmt.Println("The number is big")
		if x < 123 {
			fmt.Println("The number is also big")
		}
	} else {
		fmt.Println("The number is small")
	}
} */
