package main

import (
	"flag"
	"fmt"
)

func main() {
	name := flag.String("name", "", "optional name to personalize the greeting")
	flag.Parse()

	if *name == "" {
		fmt.Println("Hello from the Entire hackathon")
		return
	}
	fmt.Printf("Hello %s, welcome to the Entire hackathon\n", *name)
}
