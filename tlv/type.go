// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package tlv

type Type int

const (
	Invalid Type = iota
	OctetString
	Boolean
	Integer
	Unsigned
	List
	EndOfSmlMsg
)

func (t Type) String() string {
	switch t {
	case OctetString:
		return "OctetString"
	case Boolean:
		return "Boolean"
	case Integer:
		return "Integer"
	case Unsigned:
		return "Unsigned"
	case List:
		return "List"
	case EndOfSmlMsg:
		return "EndOfSmlMsg"
	}
	return "?"
}
