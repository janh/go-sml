// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package tlv

import (
	"encoding/hex"
	"encoding/json"
	"errors"
)

type Value struct {
	t      Type
	length int
	val    interface{}
}

func MakeValue(t Type, length int, val interface{}) (Value, error) {
	switch t {
	case OctetString:
		if _, ok := val.([]byte); !ok {
			return Value{}, errors.New("invalid value for OctetString")
		}
	case Boolean:
		if _, ok := val.(bool); !ok {
			return Value{}, errors.New("invalid value for OctetString")
		}
	case Integer:
		if _, ok := val.(int64); !ok {
			return Value{}, errors.New("invalid value for OctetString")
		}
	case Unsigned:
		if _, ok := val.(uint64); !ok {
			return Value{}, errors.New("invalid value for OctetString")
		}
	case List:
		if _, ok := val.([]Value); !ok {
			return Value{}, errors.New("invalid value for OctetString")
		}
	case EndOfSmlMsg:
		if val != nil {
			return Value{}, errors.New("invalid value for OctetString")
		}
	default:
		return Value{}, errors.New("invalid type")
	}

	return Value{t: t, length: length, val: val}, nil
}

func (s Value) Type() Type {
	return s.t
}

func (s Value) Length() int {
	return s.length
}

func (s Value) Val() interface{} {
	return s.val
}

func (s Value) OctetString() []byte {
	if s.t == OctetString {
		return s.val.([]byte)
	}
	return nil
}

func (s Value) Boolean() bool {
	if s.t == Boolean {
		return s.val.(bool)
	}
	return false
}

func (s Value) Integer() int64 {
	if s.t == Integer {
		return s.val.(int64)
	}
	return 0
}

func (s Value) Unsigned() uint64 {
	if s.t == Unsigned {
		return s.val.(uint64)
	}
	return 0
}

func (s Value) List() []Value {
	if s.t == List {
		return s.val.([]Value)
	}
	return nil
}

func (s Value) MarshalJSON() ([]byte, error) {
	tmp := struct {
		Type   string      `json:"type"`
		Length int         `json:"length"`
		Val    interface{} `json:"val"`
	}{
		Type:   s.t.String(),
		Length: s.length,
	}
	if s.t == OctetString {
		tmp.Val = hex.EncodeToString(s.OctetString())
	} else {
		tmp.Val = s.val
	}
	return json.Marshal(tmp)
}
