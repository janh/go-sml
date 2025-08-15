// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package meter

type Data struct {
	MeterID ID             `json:"meter_id"`
	Values  map[Type]Value `json:"values"`
}
