// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

	"3e8.eu/go/sml/tlv"
)

type OctetString []byte

func (o *OctetString) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.OctetString {
		return fmt.Errorf("can't decode value of type %s into OctetString", val.Type())
	}

	*o = OctetString(val.OctetString())
	return nil
}

func (o OctetString) MarshalJSON() ([]byte, error) {
	str := hex.EncodeToString(o)
	return json.Marshal(str)
}

type Integer8 int8

func (i *Integer8) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.Integer {
		return fmt.Errorf("can't decode value of type %s into Integer8", val.Type())
	}
	if val.Length() > 2 {
		return fmt.Errorf("can't decode value of length %d into Integer8", val.Length())
	}
	*i = Integer8(val.Integer())
	return nil
}

type Integer16 int16

func (i *Integer16) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.Integer {
		return fmt.Errorf("can't decode value of type %s into Integer16", val.Type())
	}
	if val.Length() > 3 {
		return fmt.Errorf("can't decode value of length %d into Integer16", val.Length())
	}
	*i = Integer16(val.Integer())
	return nil
}

type Integer32 int32

func (i *Integer32) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.Integer {
		return fmt.Errorf("can't decode value of type %s into Integer32", val.Type())
	}
	if val.Length() > 5 {
		return fmt.Errorf("can't decode value of length %d into Integer32", val.Length())
	}
	*i = Integer32(val.Integer())
	return nil
}

type Integer64 int64

func (i *Integer64) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.Integer {
		return fmt.Errorf("can't decode value of type %s into Integer64", val.Type())
	}
	if val.Length() > 9 {
		return fmt.Errorf("can't decode value of length %d into Integer64", val.Length())
	}
	*i = Integer64(val.Integer())
	return nil
}

type Unsigned8 uint8

func (i *Unsigned8) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.Unsigned {
		return fmt.Errorf("can't decode value of type %s into Unsigned8", val.Type())
	}
	if val.Length() > 2 {
		return fmt.Errorf("can't decode value of length %d into Unsigned8", val.Length())
	}
	*i = Unsigned8(val.Unsigned())
	return nil
}

type Unsigned16 uint16

func (i *Unsigned16) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.Unsigned {
		return fmt.Errorf("can't decode value of type %s into Unsigned16", val.Type())
	}
	if val.Length() > 3 {
		return fmt.Errorf("can't decode value of length %d into Unsigned16", val.Length())
	}
	*i = Unsigned16(val.Unsigned())
	return nil
}

type Unsigned32 uint32

func (i *Unsigned32) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.Unsigned {
		return fmt.Errorf("can't decode value of type %s into Unsigned32", val.Type())
	}
	if val.Length() > 5 {
		return fmt.Errorf("can't decode value of length %d into Unsigned32", val.Length())
	}
	*i = Unsigned32(val.Unsigned())
	return nil
}

type Unsigned64 uint64

func (i *Unsigned64) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.Unsigned {
		return fmt.Errorf("can't decode value of type %s into Unsigned64", val.Type())
	}
	if val.Length() > 9 {
		return fmt.Errorf("can't decode value of length %d into Unsigned64", val.Length())
	}
	*i = Unsigned64(val.Unsigned())
	return nil
}

type Boolean bool

func (b *Boolean) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.Boolean {
		return fmt.Errorf("can't decode value of type %s into Boolean", val.Type())
	}
	*b = Boolean(val.Boolean())
	return nil
}

type EndOfSmlMsg struct{}

func (e *EndOfSmlMsg) DecodeSML(val tlv.Value) error {
	if val.Type() != tlv.EndOfSmlMsg {
		return fmt.Errorf("can't decode value of type %s into EndOfSmlMsg", val.Type())
	}
	return nil
}
