// Command builder-sandbox greets. It exists to test familiar's builder.
package main

import (
	"flag"
	"fmt"
	"strings"
)

func greeting(name string) string { return "hello, " + name }

func shout(name string) string {
	if name == "" {
		name = "world"
	}
	return strings.ToUpper(greeting(name))
}

func farewell(name string) string { return "goodbye, " + name }

func main() {
	shoutFlag := flag.Bool("shout", false, "print the greeting in upper case")
	flag.Parse()

	if *shoutFlag {
		fmt.Println(shout("world"))
	} else {
		fmt.Println(greeting("world"))
	}
	fmt.Println(farewell("world"))
}
