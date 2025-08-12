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
	MessageBody   SML_MessageBody
	CRC16         Unsigned16
	EndOfSmlMsg   EndOfSmlMsg
}

func (m *SML_Message) DecodeSML(val tlv.Value) error {
	return decodeSequence(val, m)
}

const (
	ChoiceTagOpenRequest              = 0x100
	ChoiceTagOpenResponse             = 0x101
	ChoiceTagCloseRequest             = 0x200
	ChoiceTagCloseResponse            = 0x201
	ChoiceTagGetProfilePackRequest    = 0x300
	ChoiceTagGetProfilePackResponse   = 0x301
	ChoiceTagGetProfileListRequest    = 0x400
	ChoiceTagGetProfileListResponse   = 0x401
	ChoiceTagGetProcParameterRequest  = 0x500
	ChoiceTagGetProcParameterResponse = 0x501
	ChoiceTagSetProcParameterRequest  = 0x600
	ChoiceTagSetProcParameterResponse = 0x601
	ChoiceTagGetListRequest           = 0x700
	ChoiceTagGetListResponse          = 0x701
	ChoiceTagGetCosemRequest          = 0x800
	ChoiceTagGetCosemResponse         = 0x801
	ChoiceTagSetCosemRequest          = 0x900
	ChoiceTagSetCosemResponse         = 0x901
	ChoiceTagActionCosemRequest       = 0xa00
	ChoiceTagActionCosemResponse      = 0xa01
	ChoiceTagAttentionResponse        = 0xff01
)

type SML_MessageBody Choice

func (m *SML_MessageBody) DecodeSML(val tlv.Value) error {
	return decodeChoice(val, m, map[ChoiceTag]interface{}{
		ChoiceTagOpenRequest:              (*SML_PublicOpen_Req)(nil),
		ChoiceTagOpenResponse:             (*SML_PublicOpen_Res)(nil),
		ChoiceTagCloseRequest:             (*SML_PublicClose_Req)(nil),
		ChoiceTagCloseResponse:            (*SML_PublicClose_Res)(nil),
		ChoiceTagGetProfilePackRequest:    (*tlv.Value)(nil),
		ChoiceTagGetProfilePackResponse:   (*tlv.Value)(nil),
		ChoiceTagGetProfileListRequest:    (*tlv.Value)(nil),
		ChoiceTagGetProfileListResponse:   (*tlv.Value)(nil),
		ChoiceTagGetProcParameterRequest:  (*tlv.Value)(nil),
		ChoiceTagGetProcParameterResponse: (*tlv.Value)(nil),
		ChoiceTagSetProcParameterRequest:  (*tlv.Value)(nil),
		ChoiceTagSetProcParameterResponse: (*tlv.Value)(nil),
		ChoiceTagGetListRequest:           (*SML_GetList_Req)(nil),
		ChoiceTagGetListResponse:          (*SML_GetList_Res)(nil),
		ChoiceTagGetCosemRequest:          (*tlv.Value)(nil),
		ChoiceTagGetCosemResponse:         (*tlv.Value)(nil),
		ChoiceTagSetCosemRequest:          (*tlv.Value)(nil),
		ChoiceTagSetCosemResponse:         (*tlv.Value)(nil),
		ChoiceTagActionCosemRequest:       (*tlv.Value)(nil),
		ChoiceTagActionCosemResponse:      (*tlv.Value)(nil),
		ChoiceTagAttentionResponse:        (*tlv.Value)(nil),
	})
}
