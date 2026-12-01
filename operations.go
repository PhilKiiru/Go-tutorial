package main 

import "fmt"

func main () {
	var x int = 5
	fmt.Printf("The value to base 2 is: %b \n", x)
	fmt.Printf("The value of 3 to base 2 is: %03b \n", 3)

	x &= 3
	fmt.Printf("The value of x now using AND operator is: %03b \n",x)
}

// Operators are used to perform oprations on values and variables.
// 1. Arithmetic Operators	
// + addition
// - subtraction
// * mutliplication
// / division 
// % modulus - returns the remainder of a division
// ++ increment by 1 
// -- decrement by 1 

//2. Assignment Operators
// used to assign values to variables 
// 