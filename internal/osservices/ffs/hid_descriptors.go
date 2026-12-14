package ffs

import (
	"bytes"
	"encoding/binary"
)

// HIDDescriptors builds FunctionFS v2 descriptors for one interrupt HID
// interface. The report descriptor is supplied by the controller protocol
// package; the FunctionFS wrapper itself never interprets reports.
func HIDDescriptors(report []byte, spareIN bool) []byte {
	var body bytes.Buffer
	speed := func() {
		endpoints := byte(2)
		if spareIN {
			endpoints = 3
		}
		body.Write([]byte{9, 4, 0, 0, endpoints, 3, 0, 0, 0})
		body.Write([]byte{9, 0x21, 0x11, 0x01, 0, 1, 0x22, byte(len(report)), byte(len(report) >> 8)})
		body.Write([]byte{7, 5, 0x01, transferInterrupt, 0x40, 0, 8})
		if spareIN {
			body.Write([]byte{7, 5, 0x82, transferInterrupt, 0x08, 0, 10})
		}
		in := byte(0x82)
		if spareIN {
			in = 0x83
		}
		body.Write([]byte{7, 5, in, transferInterrupt, 0x40, 0, 8})
	}
	speed()
	speed()
	perSpeed := uint32(4)
	if spareIN {
		perSpeed = 5
	}
	const headerLen = 24
	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, uint32(descriptorsMagicV2))
	_ = binary.Write(&out, binary.LittleEndian, uint32(headerLen+body.Len()))
	_ = binary.Write(&out, binary.LittleEndian, uint32(hasFSDesc|hasHSDesc))
	_ = binary.Write(&out, binary.LittleEndian, perSpeed)
	_ = binary.Write(&out, binary.LittleEndian, perSpeed)
	_ = binary.Write(&out, binary.LittleEndian, uint32(0))
	out.Write(body.Bytes())
	return out.Bytes()
}
