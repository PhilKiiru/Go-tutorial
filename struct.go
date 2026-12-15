package main 

import "fmt"

type Parents struct {
	name string 
	age int
	children int
	job string
	salary int
}

func myParents(paren Parents) {
	fmt.Println("My name is", paren.name)
	fmt.Println("I am", paren.age, "years old.")
	fmt.Println("Has", paren.children, "children.")
	fmt.Println("I am a", paren.job, "by profession.")
	fmt.Println("I earn", paren.salary, "per month.")
}


func main () {
	var parent1 Parents
	var parent2 Parents


	// Parent 1 details 
	parent1.name = "Milka"
	parent1.age = 54
	parent1.children = 3
	parent1.job = "Nurse"
	parent1.salary = 40000

	// Parent 2 details 
	parent2.name = "Mucangi"
	parent2.age = 40
	parent2.children = 2
	parent2.job = "Businessman"
	parent2.salary = 50000

	// Calling the function
	myParents(parent1)
	myParents(parent2)
}
// Struct (Structure)
// used to store multiple values of different data types in to a single variable.
// to access any member of a struct use a (.) dot operator
// pers is paramter while Person is the type just like saying (x int) in a function.
// The only difference is the type. int is built into Go, and Person is a type you created with struct.
// test work 
/* package main 

import "fmt"

type Student struct {
	name string 
	age int 
	gender string 
	marks int 
}

func main () {

	var student1 Student 
	var student2 Student 

	// Student 1 details
	student1.name = "Jane"
	student1.age = 12
	student1.gender = "Female"
	student1.marks = 467

	// Student 2 details 
	student2.name = "John"
	student2.age = 12
	student2.gender = "Male"
	student2.marks = 478

	// Student 1 information
	fmt.Println("Name::", student1.name)
	fmt.Println("Age:", student1.age)
	fmt.Println("Gender:", student1.gender)
	fmt.Println("Marks:", student1.marks)

	// Student 2 information
	fmt.Println("Name:", student2.name)
	fmt.Println("Age:", student2.age)
	fmt.Println("Gender:", student2.gender)
	fmt.Println("Marks:", student2.marks)
} */


// one can also pass struct as function argument. The function can then access the struct's members using the dot operator.
// test work 
/* package main 

import "fmt"

type Person struct {
	name string 
	age int 
	job string 
	salary int
}

func myPerson (pers Person) {
	fmt.Println("Name: ", pers.name)
	fmt.Println("Age: ", pers.age)
	fmt.Println("Job: ", pers.job)
	fmt.Println("Salary: ", pers.salary)
}

func main () {
	var person1 Person 
	var person2 Person 

	// Person 1 details 
	person1.name = "Kamau"
	person1.age = 54
	person1.job ="Software engineer"
	person1.salary = 10000

	//Person 2 details
	person2.name = "Nyagothea"
	person2.age = 24
	person2.job = "Pilot"
	person2.salary = 40000


	// Calling the function
	myPerson(person1)
	myPerson(person2)
} */
