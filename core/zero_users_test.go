package core

import (
	"testing"
)

// A client edit on a running ZERO inbound is applied in place, like the other
// password protocols: core.UpdateInboundUsers finds the inbound and calls
// Inbound.UpdateUsers instead of reporting it unhandled (which would rebuild
// the listener and disconnect everyone else on it).
func TestUpdateInboundUsersZeroInPlace(t *testing.T) {
	c := NewCore()
	startConfig := []byte(`{
		"log": {"level": "error"},
		"inbounds": [{
			"type": "zero", "tag": "zero-in",
			"listen": "127.0.0.1", "listen_port": 0,
			"users": [{"name": "alice", "password": "pw-a"}]
		}],
		"outbounds": [{"type": "direct", "tag": "direct"}]
	}`)
	if err := c.Start(startConfig); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer c.Stop()

	updated := []byte(`{
		"type": "zero", "tag": "zero-in",
		"listen": "127.0.0.1", "listen_port": 0,
		"users": [{"name": "bob", "password": "pw-b"}]
	}`)
	handled, err := c.UpdateInboundUsers(updated)
	if err != nil {
		t.Fatalf("UpdateInboundUsers: %v", err)
	}
	if !handled {
		t.Fatal("the ZERO user table was not swapped in place; the caller would restart the inbound")
	}
}
