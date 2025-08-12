// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package types

import (
	"encoding/json"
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

func decodeList(val tlv.Value, out interface{}) error {
	v := reflect.ValueOf(out)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return errors.New("can't decode list: out is non-pointer or nil")
	}

	e := v.Elem()
	t := e.Type()

	if e.Kind() != reflect.Slice {
		return errors.New("can't decode list: out is not a pointer to a slice")
	}

	if val.Type() != tlv.List {
		return fmt.Errorf("can't decode value of type %s into list %s", val.Type(), t.Name())
	}

	list := val.List()
	length := val.Length()

	slice := reflect.MakeSlice(t, length, length)

	for i := range length {
		item := slice.Index(i)
		itemInterface := item.Addr().Interface()
		if itemDecoder, ok := itemInterface.(SMLDecoder); ok {
			err := itemDecoder.DecodeSML(list[i])
			if err != nil {
				return fmt.Errorf("failed to decode item %d into list %s: %w", i, t.Name(), err)
			}
		} else {
			return fmt.Errorf("list %s has unsupported type", t.Name())
		}
	}

	e.Set(slice)

	return nil
}

type ChoiceTag uint32

func (t ChoiceTag) MarshalJSON() ([]byte, error) {
	str := fmt.Sprintf("0x%x", t)
	return json.Marshal(str)
}

type Choice struct {
	Tag ChoiceTag
	Val interface{}
}

func decodeChoice(val tlv.Value, out interface{}, typedNils map[ChoiceTag]interface{}) error {
	choiceType := reflect.TypeOf((*Choice)(nil))

	v := reflect.ValueOf(out)
	if v.IsNil() || !v.CanConvert(choiceType) {
		return errors.New("can't decode choice: out is not a pointer to a Choice struct")
	}

	t := v.Elem().Type()
	choice, _ := v.Convert(choiceType).Interface().(*Choice)

	if val.Type() != tlv.List {
		return fmt.Errorf("can't decode value of type %s into choice %s", val.Type(), t.Name())
	}

	if val.Length() != 2 {
		return fmt.Errorf("can't decode list with length %d into choice %s", val.Length(), t.Name())
	}

	list := val.List()

	if list[0].Type() != tlv.Unsigned || list[0].Length() > 5 {
		return fmt.Errorf("can't decode value of type %s with length %d into tag for choice %s",
			list[0].Type(), list[0].Length(), t.Name())
	}

	choice.Tag = ChoiceTag(list[0].Unsigned())

	typedNil, ok := typedNils[choice.Tag]
	if !ok {
		return fmt.Errorf("unexpected tag %x for choice %s", choice.Tag, t.Name())
	}

	itemType := reflect.TypeOf(typedNil).Elem()
	if itemType == reflect.TypeOf((*tlv.Value)(nil)).Elem() {
		choice.Val = list[1]
	} else {
		item := reflect.New(itemType)
		itemInterface := item.Interface()
		if itemDecoder, ok := itemInterface.(SMLDecoder); ok {
			err := itemDecoder.DecodeSML(list[1])
			if err != nil {
				return fmt.Errorf("failed to decode into choice %s: %w", t.Name(), err)
			}
			choice.Val = item.Elem().Interface()
		} else {
			return fmt.Errorf("choice %s has unsupported type for tag %d", t.Name(), choice.Tag)
		}
	}

	return nil
}

type ImplicitChoice struct {
	Val interface{}
}

func decodeImplicitChoice(val tlv.Value, out interface{}, typedNils []interface{}) error {
	choiceType := reflect.TypeOf((*ImplicitChoice)(nil))

	v := reflect.ValueOf(out)
	if v.IsNil() || !v.CanConvert(choiceType) {
		return errors.New("can't decode implicit choice: out is not a pointer to a ImplicitChoice struct")
	}

	t := v.Elem().Type()
	choice, _ := v.Convert(choiceType).Interface().(*ImplicitChoice)

	for _, typedNil := range typedNils {
		itemType := reflect.TypeOf(typedNil).Elem()
		if itemType == reflect.TypeOf((*tlv.Value)(nil)).Elem() {
			choice.Val = val
			return nil
		} else {
			item := reflect.New(itemType)
			itemInterface := item.Interface()
			if itemDecoder, ok := itemInterface.(SMLDecoder); ok {
				err := itemDecoder.DecodeSML(val)
				if err == nil {
					choice.Val = item.Elem().Interface()
					return nil
				}
			}
		}
	}

	return fmt.Errorf("failed to decode value of type %s with length %d into implicit choice %s",
		val.Type(), val.Length(), t.Name())
}
