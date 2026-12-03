package main

import "fmt"

func main() {
	var x = 9
	var y = 10

	fmt.Printf("The value of x to base 2 is: %b \n", x)
	fmt.Printf("The value of y to base 2 is: %b \n", y)

	var z = x ^ y
	var t = z << 2

	fmt.Printf("The value of z to base 2 is: %b \n", z)
	fmt.Printf("The value of t to base 2 is now: %b \n", t)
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
// =, +=, -=, *=, /=, %=, &=, |=, ^=, <<=, >>=
// &= And assignment operator, x &= 3 is equivalent to x = x & 3
/* package main

import "fmt"

func main () {
	var x int = 5

	fmt.Printf("The value of x to base 2 is: %b \n", x)
	fmt.Printf("The value of 3 to base 2 is: %03b \n", 3)

	x &= 3

	fmt.Printf("The value of x now is: %03b \n", x)
} */
// Padding = adding extra characters on the left so the output has a fixed width.
/* Rules:
a. With 0, empty spots are filled with zeros.
b. Without 0, they are filled with spaces.
c. With -, the padding goes on the right.
d. If the number is already longer than the width, nothing is added or cut.
e. The value doesn't change, only how it looks. */

// OR operator (|=)
/* package main

import "fmt"

func main () {
	var i int = 6

	fmt.Printf("The value of 6 to base 2 is: %04b \n", i) // 0110
	fmt.Printf("The value of 4 to base 2 is: %04b \n", 4) // 0100

	i |= 4

	fmt.Printf("The value of i using the OR operator is: %04b \n", i) // 0110 | 0100 = 0110
} */

// XOR Operator (^=) - The rule: a result bit is 1 only if the two bits are different. If they're the same, it's 0.
// test work
/* package main

import "fmt"

func main () {
	var i int = 5
	fmt.Printf("The value of 5 to base 2 is: %b \n", i)
	fmt.Printf("The value of 3 to base 2 is: %03b \n", 3)

	i ^= 3

	fmt.Printf("The value of i using the XOR operator is: %03b \n", i)
} */

// >> (Right shift operator)
/* shifts the bits of the first operand to the right by the number of positions specified by the second operand.
The leftmost bits are filled with 0s. */
// Right shift (>>) pushes all the bits to the right. Bits that fall off the end are gone
// >> divides by 2 each time (bits fall off the right) and zeros fill in on the left
// test work
/* package main

import "fmt"

func main () {
	var i int = 5

	fmt.Printf("The value of 5 to base 2 is: %b \n", i)

	i >>= 2

	fmt.Printf("The value now is: %03b", i)
} */

// <<= is a left shift.
// It pushes all the bits to the left and fills the empty spots on the right with zeros.
// << multiplies by 2 each time (zeros are added on the right).
// test work
/* package main

import "fmt"

func main () {
	var i int = 5

	fmt.Printf("The value of 5 to bae 2 is: %b \n", i)

	i <<= 3

	fmt.Printf("The value for i is now: %b", i)
} */

// 3. Comparison Operators
// used to compare 2 values
/* package main

import "fmt"

func main () {
	var i int = 5
	var j int = 3

	fmt.Println(i == j)
	fmt.Println(i > j)
	fmt.Println(i < j)
	fmt.Println(i >= j)
	fmt.Println(i <= j)

} */

// 4. Logical Operators
// used to determine the logic between variables and values
// Logical and: && (AND) - returns true if both operands are true
// Logical or: || (OR) - returns true if at least one operand is true
// Logical not: ! (NOT) - returns true if the operand is false, and vice versa
// test work
/* package main

import "fmt"

func main () {
	var i int = 7

	fmt.Println(i < 10  && i < 20) // true
	fmt.Println(i < 7 || i < 10) // true
	fmt.Println(!(i < 7 || i < 10 )) // false
} */

// 5. Bitwise Operators
// are used on binaryu numbers
// check the assignment operators examples
// &, |, ^, <<, >>,

// Go doesn't pad zeros on the right, because 1000 would be a different number from 1
// If you want zeros at the end of the number itself, that's a left shift
// test work
/* package main

import "fmt"

func main() {
	var x = 9
	var y = 10

	fmt.Printf("The value of x to base 2 is: %b \n", x)
	fmt.Printf("The value of y to base 2 is: %b \n", y)

	var z = x ^ y
	var t = z << 2

	fmt.Printf("The value of z to base 2 is: %b \n", z)
	fmt.Printf("The value of t to base 2 is now: %b \n", t)
} */
