package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	input, err := os.ReadFile("../input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	instructions := strings.TrimSpace(string(input))

	colorPositions := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	// ==========================================
	// PART 1: Follow instructions in original order
	// ==========================================

	currentPosition := 0
	totalDistance := 0

	for _, instruction := range instructions {
		targetPosition, ok := colorPositions[instruction]

		if !ok {
			fmt.Println("Invalid instruction:", string(instruction))
			return
		}

		distance := (targetPosition - currentPosition + 6) % 6

		if distance == 0 {
			distance = 6
		}

		totalDistance += distance
		currentPosition = targetPosition
	}

	fmt.Println("Part 1 - Total distance traveled:", totalDistance)

	// ==========================================
	// PART 2: Greedy rearrangement
	// ==========================================

	// Step 1: Count available instructions.

	remaining := make(map[rune]int)
	remainingCount := 0

	for _, instruction := range instructions {
		remaining[instruction]++
		remainingCount++
	}

	// Step 2: Initialize a fresh robot.

	greedyPosition := 0
	greedyTotalDistance := 0

	// Step 3: Continue until every instruction is consumed.

	for remainingCount > 0 {

		// Best candidate for the current iteration.

		bestDistance := -1
		var bestInstruction rune
		bestPosition := 0

		// Step 4: Examine every available colour.

		for instruction, count := range remaining {

			// Skip colours that have been exhausted.

			if count == 0 {
				continue
			}

			targetPosition := colorPositions[instruction]

			// Calculate forward distance.

			distance := (targetPosition - greedyPosition + 6) % 6

			if distance == 0 {
				distance = 6
			}

			// Keep the instruction producing the greatest distance.

			if distance > bestDistance {
				bestDistance = distance
				bestInstruction = instruction
				bestPosition = targetPosition
			}
		}

		// Step 5: Consume the selected instruction.

		remaining[bestInstruction]--

		// Step 6: Update the robot's state.

		greedyTotalDistance += bestDistance
		greedyPosition = bestPosition

		remainingCount--
	}

	fmt.Println("Part 2 - Maximum total distance:", greedyTotalDistance)
}
