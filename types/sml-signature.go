// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"3e8.eu/go/sml/tlv"
)

type SML_Signature OctetString

func (s *SML_Signature) DecodeSML(val tlv.Value) error {
	return (*OctetString)(s).DecodeSML(val)
}

func (s SML_Signature) MarshalJSON() ([]byte, error) {
	return OctetString(s).MarshalJSON()
}
