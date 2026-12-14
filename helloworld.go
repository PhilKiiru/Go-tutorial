package main

import "fmt"

func main() {
	slice1 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 1, 3, 14, 15}
	fmt.Println(slice1)
	fmt.Println(len(slice1))
	fmt.Println(cap(slice1))

	neededNumbers := slice1[:len(slice1)-13]
	numberCopy := make([]int, len(neededNumbers))
	copy(numberCopy, neededNumbers)

	fmt.Println(neededNumbers)
	fmt.Println(numberCopy)
	fmt.Println(len(numberCopy))
	fmt.Println(cap(numberCopy))

}

// pkgm + tab = package main func main() {}
// Go compact code
// package main; import "fmt" func main () {fmt.Println("Hello World!");}

// := not used outside a function
// var can be used outside a function
// const can be used outside a function
// \n creates new lines
// \t creates a tab space
// Printf = format with %v, %T, %d, %s, etc., and you add \n yourself
// %v is used to print the VALUE of arguments
// %T is used to print the TYPE of arguments
// %% is used to show the percentage
// %#v is used to print the Go-syntax format of the value
// Use Println for quick output and Printf when you want to control the layout.
// NB: Println does not need a format specifier (eg: Println(a))
// NB: Printf needs a format specifier (eg: Printf("%v \n", a))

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

//Array
// var array_name = [6]datatype{values}
// var array_name = [...]datatatype{values}
// len(variable_name) prints the length of an array
// initializaing only the second and the eighth element
// test work
/* package main

import "fmt"

func main () {
	arr := [10]int{1:156, 7:78}

	fmt.Println(arr)
} */

// Slices are the same as arrays but more powerful and flexible
// len() function returns the length of the slice (number of elements in the slice)
// cap() function returns the capacity of the slice (number of elements the slice can grow or shrink)

//test work
/* package main

import "fmt"

func main () {
	var slicey = []string{"I", "love", "Go", "Programming", "Language"}

	fmt.Println(slicey)
	fmt.Println(len(slicey))
	fmt.Println(cap(slicey))
} */

// one can create a slice by slicing an array
// capacity = array length - start
// test work
/* package main

import "fmt"

func main () {
	arr := [6]int{10,11,12,13,14,15}
	slice1 := arr[2:4]

	fmt.Println("My slice is: ", slice1)
	fmt.Println("The length of the slice is: ", len(slice1))
	fmt.Println("The capacity of the slice is: ", cap(slice1))
} */

// The make() function can also create a slice
// syntax: slice_name := make([]type, length, capacity)
// If the capacity parameter is not defined, it will be equal to length.
// test work
/* package main

import "fmt"

func main() {
	slice1 := make([]int, 5, 10)

	fmt.Println(slice1)
	fmt.Println(len(slice1))
	fmt.Println(cap(slice1))

	slice2 := make([]int, 6)

	fmt.Println(slice2)
	fmt.Println(len(slice2))
	fmt.Println(cap(slice2))
} */

// append() function is usde to append elements to an end of a slice
// When you append and the slice is full, Go automatically makes a bigger space, copies the items over, and adds the new ones.
// Go makes the new space bigger than needed (roughly double for small slices), so the next few appends are fast.
/* package main

import "fmt"

func main() {
	slice1 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(slice1)
	fmt.Println(len(slice1))
	fmt.Println(cap(slice1))

	slice2 := append(slice1, 10, 11)
	fmt.Println(slice2)
	fmt.Println(len(slice2))
	fmt.Println(cap(slice2))
} */

// append() function is also used to append all elements of a slice to another slice
// The ... operator is used to append all elements of one slice to another slice and it's important.
// test work
/* package main

import "fmt"

func main () {
	slice1 := []int{1,2,3,4}
	slice2 := []int{5,6,7,8}
	slice3 := append(slice1, slice2...)

	fmt.Println(slice1)
	fmt.Println(slice2)
	fmt.Println(slice3)
	fmt.Println(len(slice3))
	fmt.Println(cap(slice3))
} */

// :5 means slicing from the beginning of the slice up to index 5 (excluding index 5)
// copy(destination, source)
// test work
/* package main

import "fmt"

func main() {
	slice1 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	fmt.Println(slice1)
	fmt.Println(len(slice1))
	fmt.Println(cap(slice1))

	neededNumbers := slice1[:len(slice1)-10]
	numberCopy := make([]int, len(neededNumbers))
	copy(numberCopy, neededNumbers)

	fmt.Println(neededNumbers)
	fmt.Println(numberCopy)
	fmt.Println(len(numberCopy))
	fmt.Println(cap(numberCopy))

} */
