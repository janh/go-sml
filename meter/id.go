// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package meter

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type ID []byte

func (id ID) String() string {
	if len(id) == 10 && id[0] == 0xa {
		return id.formatStandard()
	}

	if len(id) == 10 && id[0] == 0x9 && id[1] == 0x1 && isUpperCaseLetters(id[2:5]) {
		return id.formatStandard()
	}

	return hex.EncodeToString(id)
}

func (id ID) formatStandard() string {
	kind := id[1]
	mfg := id[2:5]
	block := id[5]
	number := id[6:10]

	numberUint := binary.BigEndian.Uint32(number)
	number1 := numberUint / 10000
	number2 := numberUint % 10000

	return fmt.Sprintf("%x %s%02x %04d %04d", kind, string(mfg), block, number1, number2)
}

func (id ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.String())
}

func isUpperCaseLetters(bytes []byte) bool {
	for _, b := range bytes {
		if b < 0x41 || b > 0x5A {
			return false
		}
	}
	return true
}
