package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Create a map to track visited positions
func create_plan() map[[2]int]int {
	return make(map[[2]int]int)
}

// Generate a random step direction
func random_step() (int, int) {
	rand.Seed(time.Now().UnixNano()) // Ensure randomness
	step := rand.Intn(4)

	directions := [4][2]int{
		{1, 0},  // Right
		{-1, 0}, // Left
		{0, 1},  // Up
		{0, -1}, // Down
	}

	return directions[step][0], directions[step][1]
}

// Check if the new position is inside the grid boundaries
func is_inside(grid_size int, step, current_position [2]int) bool {
	new_x := current_position[0] + step[0]
	new_y := current_position[1] + step[1]

	return (-grid_size <= new_x && new_x <= grid_size) &&
		(-grid_size <= new_y && new_y <= grid_size)
}

// Print the grid with visited positions
func print_map(grid_size int, plan map[[2]int]int) {
	fmt.Println("\nGrid Representation:")

	// Print grid from top to bottom (y-axis decreasing)
	for i := grid_size; i >= -grid_size; i-- { // Y-axis (rows)
		for j := -grid_size; j <= grid_size; j++ { // X-axis (columns)
			if plan[[2]int{j, i}] == 1 { // Visited position
				fmt.Print("* ")
			} else if j == 0 && i == 0 { // Center (0,0)
				fmt.Print("O ")
			} else {
				fmt.Print(". ") // Empty position
			}
		}
		fmt.Printf(" | %2d\n", i) // Print y-axis label
	}

	// Print x-axis labels
	fmt.Println("---------------------------------")
	fmt.Print(" ") // Offset for x-axis labels
	for j := -grid_size; j <= grid_size; j++ {
		fmt.Printf("%2d", j)
	}
	fmt.Println("\n")
}

// Main function to simulate the random walk
func main() {
	grid_size := 5
	plan := create_plan()

	// Start at (0,0)
	current_position := [2]int{0, 0}
	plan[current_position] = 1 // Mark initial position as visited

	// Random walk
	for {
		step_x, step_y := random_step()
		step := [2]int{step_x, step_y}

		// Check if new position is inside the grid
		if !is_inside(grid_size, step, current_position) {
			fmt.Print("The current location: ")
			fmt.Println(current_position)

			fmt.Print("The next step: ")
			fmt.Println(step)
			current_position[0] += step[0]
			current_position[1] += step[1]
			fmt.Println("It will take us outside the grid", current_position)

			break // Stop if the next step goes outside the grid
		}

		// Move the position
		current_position[0] += step[0]
		current_position[1] += step[1]
		plan[current_position] = 1 // Mark visited position

		// Print grid at each step
		print_map(grid_size, plan)
	}

	fmt.Println("Random walk ended outside the grid.")
}
