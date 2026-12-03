package main

import "fmt"

func main() {
	temperature := 35

	if temperature < 30 {
		fmt.Println("It is cold!!")
	} else if temperature > 30 {
		fmt.Println("It is hot!!")
	} else {
		fmt.Println("It is burning like hell !!")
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
