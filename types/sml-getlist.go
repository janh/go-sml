// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"3e8.eu/go/sml/tlv"
)

type SML_GetList_Req struct {
	ClientID OctetString
	ServerID Optional[OctetString]
	Username Optional[OctetString]
	Password Optional[OctetString]
	ListName Optional[OctetString]
}

func (glr *SML_GetList_Req) DecodeSML(val tlv.Value) error {
	return decodeSequence(val, glr)
}

type SML_GetList_Res struct {
	ClientID       Optional[OctetString]
	ServerID       OctetString
	ListName       Optional[OctetString]
	ActSensorTime  Optional[SML_Time]
	ValList        SML_List
	ListSignature  Optional[SML_Signature]
	ActGatewayTime Optional[SML_Time]
}

func (glr *SML_GetList_Res) DecodeSML(val tlv.Value) error {
	return decodeSequence(val, glr)
}

type SML_List []SML_ListEntry

func (l *SML_List) DecodeSML(val tlv.Value) error {
	return decodeList(val, l)
}

type SML_ListEntry struct {
	ObjName        OctetString
	Status         Optional[SML_Status]
	ValTime        Optional[SML_Time]
	Unit           Optional[SML_Unit]
	Scaler         Optional[Integer8]
	Value          SML_Value
	ValueSignature Optional[SML_Signature]
}

func (le *SML_ListEntry) DecodeSML(val tlv.Value) error {
	return decodeSequence(val, le)
}

type SML_Status ImplicitChoice

func (s *SML_Status) DecodeSML(val tlv.Value) error {
	return decodeImplicitChoice(val, s, []interface{}{
		(*Unsigned8)(nil),
		(*Unsigned16)(nil),
		(*Unsigned32)(nil),
		(*Unsigned64)(nil),
	})
}
