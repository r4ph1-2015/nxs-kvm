package hidrpc

import (
 "testing"
 "github.com/jetkvm/kvm/internal/switchpro"
)

func TestSwitch1ProStateMessageRoundTrip(t *testing.T) {
 want:=switchpro.State{Buttons:switchpro.Buttons{A:true,ZR:true,Home:true,DUp:true},LeftStick:switchpro.Stick{X:1234,Y:-5678},RightStick:switchpro.Stick{X:-2222,Y:3333}}
 encoded,err:=NewSwitch1ProStateMessage(want).Marshal();if err!=nil{t.Fatal(err)}
 var message Message
 if err:=Unmarshal(encoded,&message);err!=nil{t.Fatal(err)}
 got,err:=message.Switch1ProState();if err!=nil{t.Fatal(err)}
 if got!=want{t.Fatalf("state=%+v want=%+v",got,want)}
}
func TestSwitch1ProEnableValidation(t *testing.T) {
 for _,enabled:=range []bool{false,true}{
  data,_:=NewSwitch1ProEnableMessage(enabled).Marshal()
  var message Message
  if err:=Unmarshal(data,&message);err!=nil{t.Fatal(err)}
  got,err:=message.Switch1ProEnabled()
  if err!=nil||got!=enabled{t.Fatalf("enabled=%v err=%v want=%v",got,err,enabled)}
 }
 var malformed Message
 _=Unmarshal([]byte{byte(TypeSwitch1ProEnable),2},&malformed)
 if _,err:=malformed.Switch1ProEnabled();err==nil{t.Fatal("expected invalid payload")}
}
