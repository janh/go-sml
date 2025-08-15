// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package main

import (
	"fmt"
	"net/http"
	"syscall"

	"golang.org/x/term"
)

func readFromTibber(host string) error {
	fmt.Print("Password: ")
	passwordBytes, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	fmt.Println()
	if err != nil {
		return err
	}
	password := string(passwordBytes)

	client := &http.Client{}
	req, err := http.NewRequest("GET", "http://"+host+"/data.json?node_id=1", nil)
	req.SetBasicAuth("admin", password)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return readData(resp.Body)
}
