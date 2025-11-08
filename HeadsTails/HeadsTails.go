package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	for {
		var userChoice int
		fmt.Print("Make your choice:\n0. Heads\n1. Tails\nYour choice: ")
		var computerChoice int

		fmt.Fscan(os.Stdin, &userChoice)
		computerChoice = rand.Intn(2)

		switch userChoice {
		case 0:
			if computerChoice == userChoice {
				fmt.Printf("You guessed right! It was Heads (%d)!\n", userChoice)
			} else {
				fmt.Printf("You were wrong. It was Tails (%d).\n", computerChoice)
			}
		case 1:
			if computerChoice == userChoice {
				fmt.Printf("You guessed right! It was Tails (%d)!\n", userChoice)
			} else {
				fmt.Printf("You were wrong. It was Heads (%d).\n", computerChoice)
			}
		default:
			fmt.Println("Invalid input! Please enter only 0 or 1.")
		}

		fmt.Println()
	}
}
