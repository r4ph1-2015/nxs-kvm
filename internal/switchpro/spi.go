package switchpro

import "encoding/binary"

// spiImage is a deterministic neutral image.  It follows the addresses read
// by hid-nintendo: stick calibration in the 0x603d/0x6046 factory area and
// user calibration/configuration in the 0x8010 area.  Values are intentionally
// neutral rather than pretending to be measurements from a physical device.
type spiImage struct {
	factory [0x100]byte
	user    [0x100]byte
}

func newSPIImage() spiImage {
	var image spiImage
	for i := range image.factory {
		image.factory[i] = 0xff
	}
	for i := range image.user {
		image.user[i] = 0xff
	}
	copy(image.factory[0x20:], []byte{0x00, 0x40, 0x00, 0x40, 0x00, 0x40, 0x3b, 0x34, 0x00, 0x40, 0x00, 0x40, 0x00, 0x40, 0x3b, 0x34, 0x00, 0x40, 0x00, 0x40, 0x00, 0x40, 0x3b, 0x34})
	putCalibration := func(dst []byte) {
		// Six 12-bit values (X/Y for center, minimum and maximum) occupy
		// nine bytes per stick.
		putPair := func(p []byte, x, y uint16) {
			p[0] = byte(x)
			p[1] = byte(x>>8) | byte(y<<4)
			p[2] = byte(y >> 4)
		}
		for stick := 0; stick < 2; stick++ {
			p := dst[stick*9:]
			putPair(p[0:3], 2048, 2048)
			putPair(p[3:6], 0, 0)
			putPair(p[6:9], 4095, 4095)
		}
	}
	putCalibration(image.factory[0x3d:])
	putCalibration(image.user[0x10:])
	binary.LittleEndian.PutUint16(image.user[0x50:], 0x0001)
	return image
}

func (s *spiImage) read(address uint16, length byte) []byte {
	if length == 0 {
		return nil
	}
	out := make([]byte, int(length))
	var src []byte
	switch {
	case address >= 0x6000 && address < 0x6100:
		src = s.factory[:]
		address -= 0x6000
	case address >= 0x8000 && address < 0x8100:
		src = s.user[:]
		address -= 0x8000
	default:
		for i := range out {
			out[i] = 0xff
		}
		return out
	}
	if int(address) < len(src) {
		copy(out, src[int(address):min(int(address)+len(out), len(src))])
	}
	return out
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
