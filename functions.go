package main

import "fmt"

func myFamily(fname string, age int) {
	fmt.Println(fname, "is", age, "years old")
}

func main() {
	myFamily("Robinson", 35)
	myFamily("Benson", 54)
	myFamily("Duncan", 25)
	myFamily("Jane", 12)
}

// function is a block of tstatement that can be used repeatedly in a program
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
// and arguments should be pased in the same order as the parameters
