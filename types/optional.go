// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"encoding/json"
	"errors"

	"3e8.eu/go/sml/tlv"
)

type Optional[T any] struct {
	Valid bool
	Val   T
}

func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.Valid {
		tmp := struct {
			Valid bool
		}{
			Valid: o.Valid,
		}
		return json.Marshal(tmp)
	}
	tmp := struct {
		Valid bool
		Val   T
	}{
		Valid: o.Valid,
		Val:   o.Val,
	}
	return json.Marshal(tmp)
}

func (o *Optional[T]) DecodeSML(val tlv.Value) error {
	if val.Type() == tlv.OctetString && val.Length() == 1 {
		o.Valid = false
		return nil
	}

	out := interface{}(&o.Val)
	if decoder, ok := out.(SMLDecoder); ok {
		o.Valid = true
		return decoder.DecodeSML(val)
	} else {
		return errors.New("invalid Optional type")
	}

	return nil
}
