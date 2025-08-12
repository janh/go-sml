// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"3e8.eu/go/sml/tlv"
)

type SML_PublicClose_Req struct {
	GlobalSignature Optional[SML_Signature]
}

func (pcr *SML_PublicClose_Req) DecodeSML(val tlv.Value) error {
	return decodeSequence(val, pcr)
}

type SML_PublicClose_Res struct {
	GlobalSignature Optional[SML_Signature]
}

func (pcr *SML_PublicClose_Res) DecodeSML(val tlv.Value) error {
	return decodeSequence(val, pcr)
}
