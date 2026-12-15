package main 

import "fmt"

func main () {
	var a = map[string]int{"one" : 1, "two" : 2, "three" : 3, "four" : 4}

	for k,v := range a {
		fmt.Printf("%v : %v " , k,v)
	}

	fmt.Println() // between the loops ends the first line.

	var b [] string // defininmg the order 
	b = append(b, "one", "two", "three", "four")

	for _, j := range b {
		fmt.Printf("%v : %v ", j, a[j]) // a[j] looks that name up in the map to get its number.
	}


}

// Maps
// Used to store data values in key:value pairs
// The key is unique within a map while the value may not be unique.
// doesn't allow duplicate keys but allows duplicate values.
// the defualt value of a map is nil. A nil map has no keys, nor can keys be added.
// written as map[keyType]valueType{key1:value1, key2:value2,...}
// the length of map is the number of its elements (len())
// Keys are case sensitive
// test work
/* package main

import "fmt"

func main () {
	var a = map[string]string{"Name" : "Kamau", "Age" : "20", "Location" : "Murang'a"}

	b := map[string]int{"Benz" : 100000, "Toyota" : 20000, "BMW" : 500000, "Porche" : 200000}

	fmt.Println(a)
	fmt.Println(len(a))
	fmt.Println(b)
	fmt.Println(len(b))
} */

// Spell and capitalize keys exactly the same every time.
// NB: Printing a map shows keys in sorted order, with capitals first.
// test work
/* package main

import "fmt"

func main () {
var a = map[string]string{"firstName" : "Kamau", "Lastname" : "Mwangi", "age" : "30"}

fmt.Println(a)
} */

// Create a map using make() function
// NB: Println does not need a format specifier (eg: Println(a))
// NB: Printf needs a format specifier (eg: Printf("%v \n", a))
// test work
/* package main

import "fmt"

func main () {
var a = make(map[string]string)

a["firstName"] = "Mwangi"
a["lastName"] = "Njeri"
a["Age"] = "24"
a["location"] = "Kericho"

fmt.Println(a)

b := make(map[string]int)

b["benz"] = 12000000
b["bMW"] = 4000000
b["porche"] = 10000000
b["brabus"] = 700000000

fmt.Println(b)
} */

// Create an empty map
// we use the make() function mostly, the other one might result in a runtime error
// the other method for creating an empty map uses the following syntax: var a map[KeyType]ValueType
// make() function creates a real, empty map. It exists and is ready to use, so it is not nil.
// the other method No map is created
// test work
/* package main

import "fmt"

func main () {
	var a = make(map[string]string)
	var b map[string]int


	fmt.Println(a == nil) // false because it is a real empty map and its not nill
	fmt.Println(b == nil) // true because it is a nil map and no map is created
} */

// Allowed key types: boolean, numeric, string, pointer, channel, interface types, structs and arrays. Slices, maps and functions are not allowed as key types.
// Allowed value types: any type, including slices, maps and functions.

// Access the map element
// value = map_name[key]
// test work
/* package main

import "fmt"

func main() {
	var b = make(map[string]string)

	b ["firstName"] = "Kuria"
	b ["lastName"] = "Njoki"
	b ["Age"] = "45"
	b ["location"] = "Mombasa"

	fmt.Println(b["Age"])
 } */

// Updating and Adding an element to the map
// map_name[key] = value
// NB: When you print a map, Go sorts the keys alphabetically so the output is neat.
// test work
/* package main

import "fmt"

func main() {
	var b = make(map[string]string)

	b["firstname"] = "Nyambura"
	b["secondname"] = "Wairimu"
	b["age"] = "500"
	b["location"] = "Kisumu"

	fmt.Println(b)

	b["firstname"] = "Kamau" // Updating the value of an existing key
	b["age"] = "56"
	b["job"] = "Engineer" // Adding an element to the map

	fmt.Println(b)
} */

// Deleting an element from the map
// Done using a delete() function
// delete(map_name, key)
// test work
/* package main

import "fmt"

func main () {
	var a = make(map[string]string)

	a["firstName"] = "Gakure"
	a["lastName"] = "Kimonda"
	a["age"] = "60"

	fmt.Println(a)

	delete(a, "lastName") // deleting an element from a map

	fmt.Println(a)
} */

// Check for specific elements in a map
// value, ok := map_name, key
// ok is a boolean value that indicates whether the key exists in the map or not
// ok will be true if the key exists, and false if it doesn't
// // one can name the ok and value into any value of their choice
// one can aslo use (_) to check for the key instead of the value
// test work
/* package main

import "fmt"

func main () {
	var a = make(map[string]string)

	a["firstName"] = "Kiiru"
	a["lastName"] = "Maina"
	a["age"] = "48"
	a["location"] = ""

	fmt.Println(a)

	value1, ok1 := a["firstName"]
	valkab, ose := a["location"]
	value2, ok2 := a["job"] // doesnt' exist in the map so ok2 will be false
	_, ok3 := a["Age"]

	fmt.Println(value1, ok1)
	fmt.Println(valkab, ose)
	fmt.Println(value2, ok2)
	fmt.Println(ok3)
} */

// Maps are References
// Maps are references to hash tables.
// If two map variables refer to the same hash table, changing the content of one variable affect the content of the other.
// test work
/* package main

import "fmt"

func main () {
	var a = map[string]string{"firstName" : "Kiiru", "lastName" : "Mucangi", "location" : "Kangema", "age" : "67"}
	b := a // b is a reference to the same hash table as a

	fmt.Println(a)
	fmt.Println(b)


	b["lastName"] = "Kuria"

	fmt.Println(a)
	fmt.Println(b)

} */

// Iterate over a map
// use the range keyword to iterate over a map
// The order is random. It can be different every time you run it.
// k,v means key and value and can be named depending on someone's choice
// test work
/* package main

import "fmt"

func main () {
	var a = map[string]string{"firstName" : "Mbare", "lastName" : "Phil", "location" : "Kanorero", "age" : "40"}

	for k, v := range a {
		fmt.Println(k,v)
	}
} */

// Iterate Over Maps in a Specific Order
// Maps are unordered data structures.
// If you need to iterate over a map in a specific order, you must have a separate data structure that specifies that order.
// test work
/* package main

import "fmt"

func main () {
	var a = map[string]int{"firstname" : 1, "lastname" : 2, "age" : 3, "location" : 4}

	for k,v := range a {
		fmt.Printf("%v: %v ", k,v)
	}

	fmt.Println() // between the loops ends the first line.

	var b [] string // defining the order
	b = append(b, "firstname", "lastname", "age", "location")

	for _, j := range b {
		fmt.Printf("%v: %v ", j, a[j]) // a[j] looks that name up in the map to get its number.
	}

} */
