// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"3e8.eu/go/sml/tlv"
)

type SML_Unit Unsigned8

func (u *SML_Unit) DecodeSML(val tlv.Value) error {
	return (*Unsigned8)(u).DecodeSML(val)
}
