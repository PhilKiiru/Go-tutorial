package main 

import "fmt"

func main () {
	adj := []string{"Fast", "Speed", "Boost"}
	cars := []string{"Toyota", "Honda", "Benz", "Mazda"}

	for i:= 0; i < len(adj); i++ {
		for j := 0; j < len(cars); j++ {
			fmt.Println(adj[i], cars[j])
		}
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
// The outer loop moves forward only when the inner loop is done.