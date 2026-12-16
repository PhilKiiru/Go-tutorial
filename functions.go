package main 

import "fmt"

func factorial_numbers(x float64) (y float64) {
	if x > 0 {
		y = x * factorial_numbers(x-1)
	} else {
		y = 1
	}
	return 
}

func main () {
	fmt.Println(factorial_numbers(4))
}

// function is a block of statement that can be used repeatedly in a program
// function will not be executed when a page loads.
// function will be executed when it is called or invoked.
// To call the function, just write the name followed b the paranthesis () and the function will be executed.
// a function can be called multiple times
/* package main

import "fmt"

func myCar() {
	fmt.Println("I love cars!")
}

func main () {
	myCar()
} */

// Parameters
// are information that is passed to a function
// act as variables inside the function
// one can add as many as one wants (multiple parameters)
// paramters are separated with commas
// when a parameter is passed to a function is called an argument
// fname is a parameter while "Duncan" is an argument
// test work
/* package main

import "fmt"

func familyName (fname string) {
	fmt.Println("Hello", fname, "Kiiru")
}

func main () {
	familyName("Duncan")
	familyName("Robinson")
	familyName("Jane")
	familyName("Shiku")
} */

// NB: when using multiple parameters, the number of arguments and parameters should match
// and arguments should be passed in the same order as the parameters
// test work
/* package main

import "fmt"

func myCars(model string, year int) { // paramters
	fmt.Println("This", model, "was built in the year", year)
}

func main () {
	myCars("Benz", 2001)
	myCars("Toyota", 2015)
	myCars("BMW", 2030)
	myCars("TATA", 1999)

} */

// Return values
// a function can return a value to the caller
// define the data type of the return value after the parameters in the function definition
// use type return keyword inside the function
// test work
/* package main

import "fmt"

func myFunctions(x int, y int)int{
	return x + y
}

func main () {
	fmt.Println(myFunctions(10, 20))
} */

// Named Return values
// one can name the retrn values of a function
// should have a return type specified after the parameters in the function definition
// the return value returns a naked return (meaning that it it doesn't  specify the variable name)
// test work
/* package main

import "fmt"

func myFunctions(x int, y int) (result int) {
	result = x * y
	return
}

func main () {
	fmt.Println(myFunctions(100, 60))
} */

// the return statement can specify the variable name to be returned
// test work
/* package main

import "fmt"

func myFunctions(x int, y int) (results int) {
	results = x - y
	return results
}

func main () {
	fmt.Println(myFunctions(20, 15))
} */

// one can also store a return value in a variable
// test work
/* package main

import "fmt"

func myFunctions(x int, y int) (answer int) {
	answer = x + y
	return
}

func main () {
	total := myFunctions(10, 20)
	fmt.Println(total)
} */

// Multiple return values
// Go funtions can return multiple values
// test work
/* package main

import "fmt"

func myFunctions(x int, y string) (number int, test string) {
	number = x * x
	test = y + "Tchadensis"
	return
}

func main () {
	fmt.Println(myFunctions(5, "Sahelanthropus "))
} */

// one can store the multiple return values in variables
// test work
/* package main

import "fmt"

func myFunctions(x int, y string) (number int, text string) {
	number = x + 4
	text = y + "World!"
	return
}

func main () {
	a, b := myFunctions(5, "Hello ")
	fmt.Println(a, b)

} */

// if for some reason you want to ignore one of the return values, you can use the underscore _ to ignore it
// test work
/* package main

import "fmt"

func myFunctions(x int, y string) (number int, text string) {
	number = x + x
	text = y + "zenu!"
	return
}

func main () {
	// a, _ := myFunctions(5, "Habari ")
	// fmt.Println(a)

	_, b := myFunctions(10, "Habari ")
	fmt.Println(b)
} */

// NB: Code after return in the same function never runs.

// Recursions Function
// recursion function is a function that calls itself
// The return 0 here isn't used for anything, it's only there because the function must return an int.
/* for recusion, the function must call itself inside its own body and
it must have a condition to stop the recursion otherwise it will run forever
and it has to */
// test work
/* package main

import "fmt"

func testscores(number int) int {
	if number == 11 {
		return 0
	}
	fmt.Println(number)
	return(testscores(number + 1))
}

func main () {
	testscores(1)
} */


