// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package meter

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type Value struct {
	Val     int64
	Scaler  int8
	Unit    Unit
	Derived bool
}

func (v Value) factor() (factor int64, neg bool) {
	factor = 1
	switch {
	case v.Scaler > 0:
		scaler := v.Scaler
		for scaler > 0 {
			factor *= 10
			scaler--
		}
		neg = false
	case v.Scaler < 0:
		scaler := v.Scaler
		for scaler < 0 {
			factor *= 10
			scaler++
		}
		neg = true
	}
	return
}

func (v Value) ValFloat64() (out float64) {
	out = float64(v.Val)

	factor, neg := v.factor()
	if factor != 1 {
		if neg {
			out /= float64(factor)
		} else {
			out *= float64(factor)
		}
	}

	return
}

func (v Value) ValString() string {
	factor, neg := v.factor()

	if factor != 1 {
		if neg {
			num := v.Val / factor
			frac := v.Val % factor
			if frac < 0 {
				frac = -frac
			}
			return fmt.Sprintf("%d.%0*d", num, -v.Scaler, frac)
		} else {
			return strconv.FormatInt(v.Val*factor, 10)
		}
	}

	return strconv.FormatInt(v.Val, 10)
}

func (v Value) String() string {
	return v.ValString() + " " + string(v.Unit)
}

func (v Value) MarshalJSON() ([]byte, error) {
	tmp := struct {
		Val     json.RawMessage `json:"val"`
		Unit    Unit            `json:"unit"`
		Derived bool            `json:"derived,omitempty"`
	}{
		Val:     json.RawMessage(v.ValString()),
		Unit:    v.Unit,
		Derived: v.Derived,
	}
	return json.Marshal(tmp)
}
