package main

import (
	"fmt"
	"math/rand"
)

// Pseudo code
// function to setup prisoners
// function to set up cards, boxes and room
// Strategy A :- random selection
// Strategy B :- Clever selection
func main() {

	var numberOfPrisoners int = 100
	prisoners := SetupPrisoners(numberOfPrisoners)
	boxes := SetupBoxes(numberOfPrisoners)

	fmt.Println(prisoners)
	fmt.Println(boxes)

	// evalPrisoners := RandomStrategy(boxes, prisoners)
	evalPrisoners := CleverStrategy(boxes, prisoners)

	fmt.Printf("The prisoners were freed: %v\n", evalPrisoners)
}

// SetupPrisoners initializes a map of prisoners and ther respective numbers
func SetupPrisoners(num int) map[int]int {
	prisoners := make(map[int]int)

	for i := range num {
		i += 1
		prisoners[i] = i
	}

	return prisoners
}

// SetupBoxes initializes the boxes with cards containing prisoners numbers
func SetupBoxes(num int) map[int]int {
	var prisoners, cards []int
	for i := range num {
		i += 1
		prisoners = append(prisoners, i)
	}
	cards = append(cards, prisoners...)

	boxes := make(map[int]int)

	for _, card := range cards {

		if len(prisoners) == 0 {
			break
		}

		index := rand.Intn(len(prisoners))
		boxes[card] = prisoners[index]

		prisoners = append(prisoners[:index], prisoners[index+1:]...)
	}

	return boxes
}

func RandomStrategy(boxes, prisoners map[int]int) bool {

	// Loop through each prisoner
	for _, v := range prisoners {

		foundPrisonersNum := false

		prisonerBoxes := make(map[int]int, len(boxes))
		for k, val := range boxes {
			prisonerBoxes[k] = val
		}

		for i := 0; i <= 50; i++ {
			var boxKeys []int
			for n := range prisonerBoxes {
				boxKeys = append(boxKeys, n)
			}
			index := rand.Intn(len(boxKeys))
			foundNum := prisonerBoxes[boxKeys[index]]
			fmt.Printf("Rep: %v,  Prisoner Num: %v, found box %v\n", i, v, prisonerBoxes[boxKeys[index]])
			if foundNum == v {
				foundPrisonersNum = true
				break
			}
			delete(prisonerBoxes, boxKeys[index])
		}

		if !foundPrisonersNum {
			return false
		}

	}
	return true
}

func CleverStrategy(boxes, prisoners map[int]int) bool {
	for _, v := range prisoners {
		fmt.Printf("Prisoner: %v \n", v)

		foundPrisonersNum := false

		prisonerBoxes := make(map[int]int, len(boxes))
		for k, val := range boxes {
			prisonerBoxes[k] = val
		}

		index := v // start the loop with the prisoner's number

		for i := 0; i <= 50; i++ {

			foundNum := prisonerBoxes[index]
			fmt.Printf("Iter: %v,  Prisoner Num: %v, found box %v, next box %v\n", i, v, prisonerBoxes[index], prisonerBoxes[prisonerBoxes[index]])
			if foundNum == v {
				foundPrisonersNum = true
				break
			}
			delete(prisonerBoxes, index)
			index = foundNum
		}

		if !foundPrisonersNum {
			return false
		}
	}
	return true
}
