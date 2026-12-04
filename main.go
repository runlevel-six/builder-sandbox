// Command builder-sandbox greets. It exists to test familiar's builder.
package main

import "fmt"

func greeting(name string) string { return "hello, " + name }

func farewell(name string) string { return "goodbye, " + name }

func main() {
	fmt.Println(greeting("world"))
	fmt.Println(farewell("world"))
}
