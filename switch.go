package main 

import "fmt"

func main () {
	// month := 4
	month := 10

	switch month {
	case 1:
		fmt.Println("January")
	
	case 2:
		fmt.Println("February")

	case 3:
		fmt.Println("March")
	
	case 4:
		fmt.Println("April")

	case 5:
		fmt.Println("May")

	case 6:
		fmt.Println("June")
	
	default:
		fmt.Println("Invalid month")

	}
}

// switch statements selects one of may code blocks to be executed 
// the default keyword is optional and specifies code to run if there is no case match
// 1. Single case switch statement
// test work
/* package main 

import "fmt"

func main () {
	// day := 5
	day := 8

	switch day {
	case 1: 
	fmt.Println("Sunday")

	case 2: 
	fmt.Println("Monday")

	case 3: 
	fmt.Println("Tuesday")

	case 4:
	fmt.Println("Wednesday")
	
	case 5: 
	fmt.Println("Thursday")

	case 6: 
	fmt.Println("Friday")

	case 7: 
	fmt.Println("Saturday")

	default: 
	fmt.Println("Invalid day")
	}
} */

// 2. Multi-case switch statement
// test work 
/* package main 

import "fmt"

func main () {
	day := 11

	switch day {
	case 1,3,5:
		fmt.Println("Worst days!")
	
	case 2,4:
		fmt.Println("Odd days!")
	
	case 6,7:
		fmt.Println("Best days!")

	default:
		fmt.Println("What the helly!!!!!!!")
	}
} */