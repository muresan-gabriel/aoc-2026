package day1

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/muresan-gabriel/aoc-2026/utils"
)

func buildOccurencesMap(idsList []string) map[string]int {
	idsMap := make(map[string]int)

	for _, id := range idsList {
		_, idAlreadyExists := idsMap[string(id)]
		if idAlreadyExists {
			idsMap[id] += 1
		} else {
			idsMap[id] = 1
		}
	}

	return idsMap
}

func calculateResult(idsList map[string]int) int {
	result := 1
	for id := range idsList {
		parsedId, err := strconv.Atoi(id)
		utils.Check(err)
		result *= parsedId
	}

	return result
}

func getIds(occurencesMap map[string]int, numberOfIds int, typeOfIds string) map[string]int {
	keepLargest := typeOfIds == "max"
	idsList := make(map[string]int)

	for id, occurence := range occurencesMap {
		if len(idsList) < numberOfIds {
			idsList[id] = occurence
			continue
		}

		edgeId, edgeOccurence := worstKept(idsList, keepLargest)
		if isWorse(edgeOccurence, occurence, keepLargest) {
			delete(idsList, edgeId)
			idsList[id] = occurence
		}
	}

	return idsList
}

func worstKept(idsList map[string]int, keepLargest bool) (string, int) {
	edgeId := ""
	edgeOccurence := -1

	for id, occurence := range idsList {
		if edgeOccurence == -1 || isWorse(occurence, edgeOccurence, keepLargest) {
			edgeId = id
			edgeOccurence = occurence
		}
	}

	return edgeId, edgeOccurence
}

func isWorse(occurence int, other int, keepLargest bool) bool {
	if keepLargest {
		return occurence < other
	}

	return occurence > other
}

func Day1() {
	input, err := os.ReadFile("./day1/day1_input")
	utils.Check(err)
	idsList := strings.Split(string(input), "\r\n")

	idsMap := buildOccurencesMap(idsList)

	maxList := getIds(idsMap, 3, "max")
	mostCommonMultiplication := calculateResult(maxList)
	fmt.Printf("Day 1 [First Half]: %d\n", mostCommonMultiplication)

	minList := getIds(idsMap, 3, "min")
	mostUncommonMultiplication := calculateResult(minList)
	fmt.Printf("Day 1 [Second Half]: %d\n", mostUncommonMultiplication)

	fmt.Println("---")
}
