// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"3e8.eu/go/sml/tlv"
)

type SML_Value ImplicitChoice

func (v *SML_Value) DecodeSML(val tlv.Value) error {
	return decodeImplicitChoice(val, v, []interface{}{
		(*Boolean)(nil),
		(*OctetString)(nil),
		(*Integer8)(nil),
		(*Integer16)(nil),
		(*Integer32)(nil),
		(*Integer64)(nil),
		(*Unsigned8)(nil),
		(*Unsigned16)(nil),
		(*Unsigned32)(nil),
		(*Unsigned64)(nil),
		(*SML_ListType)(nil),
	})
}

const (
	ChoiceTagSMLTime = 0x1
)

type SML_ListType Choice

func (lt *SML_ListType) DecodeSML(val tlv.Value) error {
	return decodeChoice(val, lt, map[ChoiceTag]interface{}{
		ChoiceTagSMLTime: (*SML_Time)(nil),
	})
}
