// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"3e8.eu/go/sml/tlv"
)

type SML_PublicOpen_Req struct {
	CodePage   Optional[OctetString]
	ClientID   OctetString
	ReqFileID  OctetString
	ServerID   Optional[OctetString]
	Username   Optional[OctetString]
	Password   Optional[OctetString]
	SMLVersion Optional[Unsigned8]
}

func (por *SML_PublicOpen_Req) DecodeSML(val tlv.Value) error {
	return decodeSequence(val, por)
}

type SML_PublicOpen_Res struct {
	CodePage   Optional[OctetString]
	ClientID   Optional[OctetString]
	ReqFileID  OctetString
	ServerID   OctetString
	RefTime    Optional[SML_Time]
	SMLVersion Optional[Unsigned8]
}

func (por *SML_PublicOpen_Res) DecodeSML(val tlv.Value) error {
	return decodeSequence(val, por)
}
