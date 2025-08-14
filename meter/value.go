// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package meter

import (
	"strconv"
)

type Value struct {
	Val     float64 `json:"val"`
	Unit    Unit    `json:"unit"`
	Derived bool    `json:"derived,omitempty"`
}

func (v Value) String() string {
	return strconv.FormatFloat(v.Val, 'f', -1, 64) + " " + string(v.Unit)
}
