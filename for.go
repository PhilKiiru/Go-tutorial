package main

import "fmt"

func main () {
	animals := []string{"Cow", "Dog", "Sheep", "Spider"}

	for anim, als := range animals {
		fmt.Println(anim, als)
	}
}

// for loop loops through a block of code a number of times
// for loop is the only loop statement in
// Iteration is an execution of a loop
// for loop can take up to 3 statements (initialization, condition, increment/decrement) eg: i:=0; i < 5; i++
/* statement2 is the condition that is evaluated before each iteration of the loop.
If the condition evaluates to true, the loop continues. If it evaluates to false, the loop ends. */
// test work
/*package main

import "fmt"

func main () {
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}
*/

// continue statement
// used to skip the current iteration of a loop and continue with the next iteration
// test work
/* package main

import "fmt"

func main () {
	for i := 7; i <= 15; i++ {
		if i == 11 {
			continue
		}
		fmt.Println(i)
	}
} */

// break statement
// used to break or terminate a loop or switch statement before it has completed all its iterations
// test work
/* package main

import "fmt"

func main () {
	for i := 0; i < 5; i++ {
		if i == 3 {
			break
		}
		fmt.Println(i)
	}
} */

// NB: continue and break statements are used with conditions

// Nested loops
// it is posible to put a loop inside another loop.
// the inner loop restarts and finishes completely on every pass of the outer loop.
// the inner loop will be executed for each iteration of the outer loop.
// The outer loop moves forward only when the inner loop is done.
// test work 
/* package main

import "fmt"

func main() {
	hominins := []string{"Homo", "Australopithecus", "Ardipithecus"}
	subHumans := []string{"Sapiens", "Tugenensis", "Erectus", "Habilis", "Kadabba", "Ramidus", "Afarensis", "Africanus"}

	for i := 0; i < len(hominins); i++ {
		if i == 1 {
			break
		}
		for j := 0; j < len(subHumans); j++ {
			if j == 1 || j == 4 || j == 5 || j == 6 || j == 7 {
				continue
			}

			fmt.Println(hominins[i], subHumans[j])
		}
	}

	for i := 1; i < len(hominins); i++ {
		if i == 2 {
			break
		}

		for j := 1; j < len(subHumans); j++ {
			if j < 6 {
				continue
			}

			fmt.Println(hominins[i], subHumans[j])
		}
	}

	for i := 2; i < len(hominins); i++ {
		for j := 4; j < len(subHumans); j++ {
			if j < 4 || j >= 6 {
				continue
			}

			fmt.Println(hominins[i], subHumans[j])
		}
	}
} */

// Range Keyword 
// Used to iterate more easily through elements of an array, slice and map 
// it returns both the index(idx) and the value(val)
// test work 
/* package main 

import "fmt"

func main () {
	fruits := []string{"Mango", "Apple", "Watermelon", "Banana"}

	for index, value := range fruits {
		fmt.Println(index, value)
	}
} */

// you can name the index and values the way you want 
// test work
/* package main

import "fmt"

func main () {
	animals := []string{"Cow", "Dog", "Sheep", "Spider"}

	for anim, als := range animals {
		fmt.Println(anim, als)
	}
} */

// to only show the value or the index, one can omit the other using an underscoore(_)
// test work 
/* package main 

import "fmt"

func main () {
	cities := []string{"Nairobi", "Kisumu", "Mombasa", "Murang'a"}

	for _, value := range cities {
		fmt.Println(value)
	}
} */
