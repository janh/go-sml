// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package sml

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
)

// ReadFile finds an SML file from the given io.Reader, and returns its content, without escape
// sequences. It only returns when it has found a complete message, or on error (including EOF).
// Leading data, such as a partial message, or non-SML data, is silently ignored.
func ReadFile(reader io.Reader) ([]byte, error) {
	var buf bytes.Buffer

	r := bufio.NewReader(reader)

	err := findFileStart(&buf, r)
	if err != nil {
		return nil, err
	}

	err = readFileUntilEnd(&buf, r)
	if err != nil {
		return nil, err
	}

	data := buf.Bytes()

	checksum := binary.BigEndian.Uint16(data[len(data)-2:])
	actualChecksum := calculateChecksum(data[:len(data)-2])
	if checksum != actualChecksum {
		return nil, fmt.Errorf("invalid checksum: %04x != %04x", checksum, actualChecksum)
	}

	padding := data[len(data)-3]
	if padding > 3 {
		return nil, fmt.Errorf("invalid padding value: %d", padding)
	}

	content := data[8 : len(data)-8-int(padding)]

	return content, nil
}

func findFileStart(buf *bytes.Buffer, r *bufio.Reader) error {
	var last8 uint64

	for {
		val, err := r.ReadByte()
		if err != nil {
			return err
		}
		last8 = last8<<8 | uint64(val)

		if last8 == 0x1b1b1b1b01010101 {
			// found start escape sequence
			buf.Write([]byte{0x1b, 0x1b, 0x1b, 0x1b, 0x01, 0x01, 0x01, 0x01})
			return nil
		}
	}
}

func readFileUntilEnd(buf *bytes.Buffer, r *bufio.Reader) error {
	var last4 uint32

	for {
		val, err := r.ReadByte()
		if err != nil {
			return err
		}

		last4 = last4<<8 | uint32(val)

		// read content
		buf.WriteByte(val)

		if last4 == 0x1b1b1b1b {
			// found escape sequence: check next 4 bytes
			escape := make([]byte, 4)
			_, err = io.ReadFull(r, escape)
			if err != nil {
				return err
			}
			escapeUint := binary.BigEndian.Uint32(escape)

			switch {

			case escapeUint == 0x1b1b1b1b:
				// found another escape sequence: skip
				buf.Write(escape)
				last4 = 0

			case escape[0] == 0x1a:
				// found file end: return
				buf.Write(escape)
				return nil

			default:
				// unexpected value
				return fmt.Errorf("unexpected escape sequence: %08x", escapeUint)

			}
		}
	}
}

func calculateChecksum(buf []byte) uint16 {
	var poly uint16 = 0x8408
	var crc uint16 = 0xffff

	for _, b := range buf {
		crc ^= uint16(b)

		for _ = range 8 {
			if (crc & 0x0001) != 0 {
				crc = (crc >> 1) ^ poly
			} else {
				crc >>= 1
			}
		}
	}

	crc ^= 0xffff

	return bits.ReverseBytes16(crc)
}
