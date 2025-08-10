// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"errors"
	"fmt"
	"reflect"

	"3e8.eu/go/sml/tlv"
)

type SMLDecoder interface {
	DecodeSML(val tlv.Value) error
}

func decodeSequence(val tlv.Value, out interface{}) error {
	v := reflect.ValueOf(out)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return errors.New("can't decode sequence: out is non-pointer or nil")
	}

	e := v.Elem()
	t := e.Type()

	if e.Kind() != reflect.Struct {
		return errors.New("can't decode sequence: out is not a pointer to a struct")
	}

	if val.Type() != tlv.List {
		return fmt.Errorf("can't decode value of type %s into sequence %s", val.Type(), t.Name())
	}

	if val.Length() != t.NumField() {
		return fmt.Errorf("can't decode list with length %d into sequence %s", val.Length(), t.Name())
	}

	list := val.List()

	for i := range t.NumField() {
		field := t.Field(i)
		fieldInterface := e.Field(i).Addr().Interface()

		switch fieldVal := fieldInterface.(type) {
		case SMLDecoder:
			err := fieldVal.DecodeSML(list[i])
			if err != nil {
				return fmt.Errorf("failed to decode into field %s of sequence %s: %w",
					field.Name, t.Name(), err)
			}
		case *tlv.Value:
			*fieldVal = list[i]
		default:
			return fmt.Errorf("field %s of sequence %s has unsupported type", field.Name, t.Name())
		}
	}

	return nil
}
