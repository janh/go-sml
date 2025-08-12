// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"3e8.eu/go/sml/tlv"
)

const (
	ChoiceTagSecIndex       = 0x1
	ChoiceTagTimestamp      = 0x2
	ChoiceTagLocalTimestamp = 0x3
)

type SML_Time Choice

func (t *SML_Time) DecodeSML(val tlv.Value) error {
	return decodeChoice(val, t, map[ChoiceTag]interface{}{
		ChoiceTagSecIndex:       (*Unsigned32)(nil),
		ChoiceTagTimestamp:      (*SML_Timestamp)(nil),
		ChoiceTagLocalTimestamp: (*SML_TimestampLocal)(nil),
	})
}

type SML_Timestamp Unsigned32

func (ts *SML_Timestamp) DecodeSML(val tlv.Value) error {
	return (*Unsigned32)(ts).DecodeSML(val)
}

type SML_TimestampLocal struct {
	Timestamp        SML_Timestamp
	LocalOffset      Integer16
	SeasonTimeOffset Integer16
}

func (tsl *SML_TimestampLocal) DecodeSML(val tlv.Value) error {
	return decodeSequence(val, tsl)
}
