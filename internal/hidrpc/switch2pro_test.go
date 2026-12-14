package hidrpc

import (
	"testing"

	"github.com/jetkvm/kvm/internal/switch2pro"
)

func TestSwitch2ProStateMessageRoundTrip(t *testing.T) {
	want := switch2pro.State{
		Buttons: switch2pro.Buttons{A:true, ZR:true, Home:true, C:true},
		LeftStick: switch2pro.Stick{X:1234,Y:-5678},
		RightStick: switch2pro.Stick{X:-2222,Y:3333},
	}
	encoded, err := NewSwitch2ProStateMessage(want).Marshal()
	if err != nil { t.Fatal(err) }
	var message Message
	if err := Unmarshal(encoded, &message); err != nil { t.Fatal(err) }
	got, err := message.Switch2ProState()
	if err != nil { t.Fatal(err) }
	if got != want { t.Fatalf("state = %+v, want %+v", got, want) }
}

func TestSwitch2ProEnableMessageValidation(t *testing.T) {
	for _, enabled := range []bool{false,true} {
		data, _ := NewSwitch2ProEnableMessage(enabled).Marshal()
		var message Message
		if err := Unmarshal(data, &message); err != nil { t.Fatal(err) }
		got, err := message.Switch2ProEnabled()
		if err != nil || got != enabled { t.Fatalf("enabled = %v, err = %v; want %v", got, err, enabled) }
	}
	var malformed Message
	_ = Unmarshal([]byte{byte(TypeSwitch2ProEnable), 2}, &malformed)
	if _, err := malformed.Switch2ProEnabled(); err == nil { t.Fatal("expected invalid payload") }
}
