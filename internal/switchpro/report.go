// Package switchpro implements the original Nintendo Switch Pro Controller
// (NS1) USB input report format. It is separate from switch2pro because the
// controller generations use different USB identities and wire reports.
package switchpro

import "fmt"

const (
 VendorID uint16 = 0x057e
 ProductID uint16 = 0x2009
 InputReportID byte = 0x30
 InputReportSize = 49
 OutputSubcommand byte = 0x01
 OutputRumble byte = 0x10
 OutputInit byte = 0x80
 InputSubcommandReply byte = 0x21
 InputInitReply byte = 0x81
)

type Buttons struct {
 Y, X, B, A bool
 RightSL, RightSR, R, ZR bool
 Minus, Plus, RightStick, LeftStick bool
 Home, Capture bool
 DDown, DUp, DRight, DLeft bool
 LeftSL, LeftSR, L, ZL bool
}
type Stick struct { X, Y int16 }
type State struct { Buttons Buttons; LeftStick, RightStick Stick }

func axis12(v int16) uint16 {
 n:=int32(v)
 if n<0 { return uint16(2047+n*2047/32768) }
 return uint16(2047+n*2048/32767)
}
func packStick(dst []byte,s Stick) {
 x,y:=axis12(s.X),axis12(s.Y)
 dst[0]=byte(x); dst[1]=byte((x>>8)|((y&15)<<4)); dst[2]=byte(y>>4)
}

// EncodeInputReport returns the 49-byte report 0x30, including its report ID.
// IMU bytes are zero until a sensor source is implemented.
func EncodeInputReport(s State,counter byte) [InputReportSize]byte {
 var r [InputReportSize]byte
 r[0]=InputReportID; r[1]=counter; r[2]=0x91
 b:=s.Buttons
 for i,v:=range []bool{b.Y,b.X,b.B,b.A,b.RightSL,b.RightSR,b.R,b.ZR} { if v { r[3]|=1<<uint(i) } }
 for i,v:=range []bool{b.Minus,b.Plus,b.RightStick,b.LeftStick,b.Home,b.Capture} { if v { r[4]|=1<<uint(i) } }
 for i,v:=range []bool{b.DDown,b.DUp,b.DRight,b.DLeft,b.LeftSL,b.LeftSR,b.L,b.ZL} { if v { r[5]|=1<<uint(i) } }
 packStick(r[6:9],s.LeftStick); packStick(r[9:12],s.RightStick)
 return r
}

func DecodeInputReport(r []byte) (State,error) {
 if len(r)!=InputReportSize || r[0]!=InputReportID {
  id:=byte(0); if len(r)>0 { id=r[0] }
  return State{},fmt.Errorf("invalid Switch Pro input report: id=%d length=%d",id,len(r))
 }
 unpack:=func(src []byte) Stick {
  x:=uint16(src[0])|uint16(src[1]&15)<<8
  y:=uint16(src[1]>>4)|uint16(src[2])<<4
  signed:=func(v uint16) int16 { if v>=2047 { return int16(int32(v-2047)*32767/2048) }; return int16(-int32(2047-v)*32768/2047) }
  return Stick{X:signed(x),Y:signed(y)}
 }
 a,c,d:=r[3],r[4],r[5]
 return State{Buttons:Buttons{
  Y:a&1!=0,X:a&2!=0,B:a&4!=0,A:a&8!=0,RightSL:a&16!=0,RightSR:a&32!=0,R:a&64!=0,ZR:a&128!=0,
  Minus:c&1!=0,Plus:c&2!=0,RightStick:c&4!=0,LeftStick:c&8!=0,Home:c&16!=0,Capture:c&32!=0,
  DDown:d&1!=0,DUp:d&2!=0,DRight:d&4!=0,DLeft:d&8!=0,LeftSL:d&16!=0,LeftSR:d&32!=0,L:d&64!=0,ZL:d&128!=0,
 },LeftStick:unpack(r[6:9]),RightStick:unpack(r[9:12])},nil
}
