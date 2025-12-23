package main

import (
	"bufio"
	"fmt"
	"os"
)

// DemoBufio demonstrates bufio usage for reading input
func DemoBufio() {
	var reader *bufio.Reader
	var name string
	var err error
	reader = bufio.NewReader(os.Stdin)
	fmt.Println("Enter your name: ")
	name, err = reader.ReadString('\n')
	fmt.Println("name", name)
	fmt.Println("error", err)

	var (
		age       string
		age_error error
	)

	fmt.Println("Enter your age: ")
	age, age_error = reader.ReadString('\n')
	fmt.Println("age", age)
	fmt.Println("age_error", age_error)
}
