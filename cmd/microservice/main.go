package main

import "os"

var osExit = os.Exit

func main() {
	osExit(Run("."))
}
