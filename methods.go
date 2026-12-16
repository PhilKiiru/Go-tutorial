package main 

import (
	"fmt"
	"math"
)

type Count struct {
	X, Y float64 
}

func (a Count) Abs() float64 {
	return math.Sqrt(a.X * a.X + a.Y * a.Y)
}

func main () {
	a := Count{3,4}
	fmt.Println(a.Abs())
}

// Methods 
// A method is a function with a special receiver argument.
// The receiver is specified between the func keyword and the method name.(appears before the method name)
// The receiver can be a value or a pointer to a struct.
// test work 
/* package main 

import (
	"fmt"
	"math"
)

type Count struct {
	X, Y float64 
}

func (a Count)// receiver Abs() // method float64 // return type{
	return math.Sqrt(a.X * a.X + a.Y * a.Y)
}

func main () {
	a := Count{3,4} // creating a struct 
	fmt.Println(a.Abs())
} */