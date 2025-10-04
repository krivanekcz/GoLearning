package main

import "fmt"

func main() {
	age, congrats := 30, "happy birthday"

	fmt.Printf(
		"%q %v\n",
		congrats,
		age)
}
