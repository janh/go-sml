// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"3e8.eu/go/sml/tlv"
)

type SML_Message struct {
	TransactionID OctetString
	GroupNo       Unsigned8
	AbortOnError  Unsigned8
	MessageBody   tlv.Value
	CRC16         Unsigned16
	EndOfSmlMsg   EndOfSmlMsg
}

func (m *SML_Message) DecodeSML(val tlv.Value) error {
	return decodeSequence(val, m)
}
