package main

import "fmt"

func main() {
	var i = [3]int{1, 2, 3}
	j := [5]int{4, 5, 6, 7, 8}

	fmt.Println(i)
	fmt.Println(j)
}

// pkgm + tab = package main func main() {}
// Go compact code
// package main; import "fmt" func main () {fmt.Println("Hello World!");}

// := not used outside a function
// var can be used outside a function
// const can be used outside a function
// \n creates new lines
// Printf = format with %v, %T, %d, %s, etc., and you add \n yourself
// %v is used to print the VALUE of arguments
// %T is used to print the TYPE of arguments
// %% is used to show the percentage
// %#v is used to print the Go-syntax format of the value

//test work
/* func main () {
	var i int = 56
	var j string = "Boy!"

	//i
	fmt.Printf("The value of i is: %v and its type is: %T\n", i,i)
	fmt.Printf("The percentage of i is: %v%% and it's Go-format is: %#v\n", i,i)

	//j
	fmt.Printf("The value of j is: %v and its type is: %T\n", j,j)
	fmt.Printf("The percentage of j is: %v%% and its Go-format is: %#v", j,j)
} */

// The default value for boolean is false
// The default value for integer is int
// The default value for float is float64
// Signed integers (int) stores both negative and positive values
// Unsigned integers (uint) store non negative values only
// String values must be surrounded by double quotes

// test work
/* package main

import "fmt"

func main () {
	var i int = 567
	var x int
	var j string = "Sunny!"
	var y string
	var t float32 = 65
	var u float32
	var c float64
	var g bool
	d := true

	fmt.Println(i)
	fmt.Println(x)
	fmt.Println(j)
	fmt.Println(y)
	fmt.Println(t)
	fmt.Println(u)
	fmt.Println(c)
	fmt.Println(g)
	fmt.Println(d)
} */
