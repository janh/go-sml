// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package main

import (
	"encoding/json"
	"fmt"
	"io"

	"3e8.eu/go/sml"
)

func readData(reader io.Reader) error {
	data, err := sml.ReadFile(reader)
	if err != nil {
		return err
	}

	fmt.Println("Raw file:")
	fmt.Println(data)
	fmt.Println()

	values, err := sml.ParseValues(data)
	if err != nil {
		return err
	}

	valuesJSON, _ := json.Marshal(values)
	fmt.Println("TLV values:")
	fmt.Println(string(valuesJSON))
	fmt.Println()

	messages, err := sml.DecodeMessages(values)
	if err != nil {
		return err
	}

	messagesJSON, _ := json.Marshal(messages)
	fmt.Println("SML messages:")
	fmt.Println(string(messagesJSON))
	fmt.Println()

	meterData, err := sml.ExtractMeterData(messages)
	if err != nil {
		return err
	}

	meterDataJSON, _ := json.Marshal(meterData)
	fmt.Println("Meter readings:")
	fmt.Println(string(meterDataJSON))
	fmt.Println()

	return nil
}
