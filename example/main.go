// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	var filename string
	var tibberHost string

	flag.StringVar(&filename, "file", "", "file containing SML data to read")
	flag.StringVar(&tibberHost, "tibber", "", "hostname or IP address of Tibber Pulse Bridge")
	flag.Parse()

	switch {
	case filename != "":
		err := readFromFile(filename)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	case tibberHost != "":
		err := readFromTibber(tibberHost)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Printf("  %s -file filename\n", os.Args[0])
	fmt.Printf("  %s -tibber host\n", os.Args[0])
	fmt.Println()

	fmt.Println("Options:")
	flag.PrintDefaults()
	fmt.Println()

	os.Exit(2)
}
