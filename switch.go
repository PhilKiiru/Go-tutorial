package main 

import "fmt"

func main () {
	day := 5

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
	}
}

// switch statements selects one of may code blocks to be executed 
// the default keyword is optional and specifies code to run if there is no case match 