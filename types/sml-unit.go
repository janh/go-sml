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

var (
	UnitDegrees   = SML_Unit(8)
	UnitWatts     = SML_Unit(27)
	UnitWattHours = SML_Unit(30)
	UnitAmperes   = SML_Unit(33)
	UnitVolts     = SML_Unit(35)
	UnitHertz     = SML_Unit(44)
)
