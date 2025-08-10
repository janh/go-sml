// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package sml

import (
	"3e8.eu/go/sml/tlv"
	"3e8.eu/go/sml/types"
)

// DecodeMessages decodes TLV values to actual SML message types. It returns a list of messages, or
// an error.
func DecodeMessages(values []tlv.Value) ([]types.SML_Message, error) {
	messages := []types.SML_Message{}

	for _, val := range values {
		var msg types.SML_Message
		err := msg.DecodeSML(val)
		if err != nil {
			return []types.SML_Message{}, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}
