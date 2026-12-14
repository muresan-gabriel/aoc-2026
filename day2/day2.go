package day2

import (
	"fmt"
	"os"

	"github.com/muresan-gabriel/aoc-2026/utils"
)

func findDistance(robotProgram string) int {
	baseWaypoints := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}
	distance := 0
	currentPos := "r"

	for _, instruction := range robotProgram {
		parsedInstruction := string(instruction)
		if currentPos == parsedInstruction {
			distance += 6
			continue
		} else {
			diff := baseWaypoints[parsedInstruction] - baseWaypoints[currentPos]

			if diff < 0 {
				diff += 6
			}

			distance += diff

			waypointValue := utils.GetMapKey(baseWaypoints, baseWaypoints[parsedInstruction])
			currentPos = waypointValue
		}
	}

	return distance
}

func Day2() {
	input, err := os.ReadFile("./day2/day2_input")
	utils.Check(err)

	firstRobotProgram := string(input)
	firstHalfDistance := findDistance(firstRobotProgram)

	fmt.Println("Day 2 [First Half]: ", firstHalfDistance)
}
