package main

import (
	"fmt"
	"os"
	"bufio"
	"math/rand/v2"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Welcome to the Guessing Game!")
	fmt.Println("I have selected a number between 1 and 100. Can you guess it?")

	x := rand.Int64N(n, int64)
	


	scanner := bufio.NewScanner(os.Stdin)
	guesses := [10]int64{}

	for i := range guess {
		fmt.Printf("What is your guess? ")
		scanner.Scan()
		guesses := scanner.Text()
		guesses := strings.TrimSpace(guesses)
		
		guessesInteger, err := strconv.ParseInt(guesses, 10, 64)
		if err != nil {
			fmt.Println("Invalid input. Please enter a number.")
			continue
		}

		switch {
			case guessesInteger < x:
				fmt.Println("Too low! Try again.")
			case guessesInteger > x:
				fmt.Println("Too high! Try again.")
			case guessesInteger == x:
				fmt.Printf("Congratulations! You've guessed the number in %d attempts!\n", i+1)
				return
		}
		guesses[i] = guessesInteger
	}		

	fmt.Printf("You've used all your attempts. The number was: %d\n", x)

}