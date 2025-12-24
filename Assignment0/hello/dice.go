package main

import (
	"fmt"
	"math/rand"
	"time"
)

// roll generates a random number between 1 and 6
func roll() int {
	return rand.Intn(6) + 1
}

// rollTwoDice rolls two dice in parallel and sends the sum to a channel
func rollTwoDice(ch chan int) {
	// Create two dice rolls in separate goroutines
	dice1 := roll()
	dice2 := roll()

	// Send the sum to the channel
	ch <- dice1 + dice2
}

func main() {
	rand.Seed(time.Now().UnixNano()) // Seed random number generator

	var results [14]int

	// Create a channel to collect roll results
	ch := make(chan int)

	// Run 100 dice rolls concurrently
	for i := 0; i < 10000; i++ {
		go rollTwoDice(ch) // Launch goroutine
	}

	// Collect results from the channel and map them
	for i := 0; i < 10000; i++ {
		sum := <-ch                 // Receive from channel
		var temp = results[sum] + 1 // Increment count
		results[sum] = temp
	}

	for i := 2; i <= 12; i++ {
		fmt.Println("The amount of ", i, ": ", results[i])
	}
}
