package main 

import "fmt"

func main () {
	var a = make(map[string]string) // The map is empty now
	a["firstName"] = "Kamau"
	a["LastName"] = "Mucangi"
	a["Age"] = "35"
	a["Location"] = "Kangema"

	fmt.Println(a)
	fmt.Printf("%v\n", a)
}


// Maps 
// Used to store data values in key:value pairs 
// The key is unique within a map while the value may not be unique.
// doesn't allow duplicate keys but allows duplicate values.
// the defualt value of a map is nil. A nil map has no keys, nor can keys be added.
// written as map[keyType]valueType{key1:value1, key2:value2,...}
// the length of map is the numner of its elements (len())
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

// Create amap using make() function 
// NB: Println does not need a format specifier (eg: Println(a))
// NB: Printf needs a format specifier (eg: Printf("%v \n", a))