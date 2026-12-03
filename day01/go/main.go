package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("../input.txt")
	frequency := make(map[int]int)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	var firstID, secondID, thirdID int
	var firstFreq, secondFreq, thirdFreq int
	input := strings.Split(string(data), "\n")
	for _, value := range input {
		if strings.TrimSpace(value) == "" {
			continue
		}
		value, err := strconv.Atoi(value)
		if err != nil {
			fmt.Println("Conversion error:", err)
			return
		}
		frequency[value]++
	}
	for id, count := range frequency {

		if count > firstFreq {
			thirdFreq = secondFreq
			thirdID = secondID

			secondFreq = firstFreq
			secondID = firstID

			firstFreq = count
			firstID = id

		} else if count > secondFreq {
			thirdFreq = secondFreq
			thirdID = secondID

			secondFreq = count
			secondID = id

		} else if count > thirdFreq {
			thirdFreq = count
			thirdID = id
		}

	}
	fmt.Println("Top 3 IDs with highest frequency:")
	fmt.Println("1st ID:", firstID, "Frequency:", firstFreq)
	fmt.Println("2nd ID:", secondID, "Frequency:", secondFreq)
	fmt.Println("3rd ID:", thirdID, "Frequency:", thirdFreq)
	result := firstID * secondID * thirdID
	fmt.Println("Result of multiplying the top 3 IDs:", result)

}
