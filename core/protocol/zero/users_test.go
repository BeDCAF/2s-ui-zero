package zero

import (
	"context"
	"net"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/auth"
	N "github.com/sagernet/sing/common/network"
)

// captureRouter records the user the inbound attributed a connection to.
// Everything else is left to the embedded (nil) router: the test never routes.
type captureRouter struct {
	adapter.Router
	user string
}

func (r *captureRouter) RouteConnectionEx(_ context.Context, _ net.Conn, metadata adapter.InboundContext, _ N.CloseHandlerFunc) {
	r.user = metadata.User
}

func newTestInbound(t *testing.T, users []option.ZeroUser) (*Inbound, *captureRouter) {
	t.Helper()
	router := &captureRouter{}
	raw, err := NewInbound(context.Background(), router, log.NewNOPFactory().Logger(), "zero-in", option.ZeroInboundOptions{Users: users})
	if err != nil {
		t.Fatalf("NewInbound: %v", err)
	}
	in, ok := raw.(*Inbound)
	if !ok {
		t.Fatalf("NewInbound returned %T", raw)
	}
	return in, router
}

// UpdateUsers rewrites the table under live sessions. The service is keyed by
// user name, so removing a user from the middle cannot rename every later one
// the way a list position would; a connection authenticated as "carol" must be
// attributed to carol, not to whatever happened to sit at her index.
func TestUpdateUsersInPlace(t *testing.T) {
	in, router := newTestInbound(t, []option.ZeroUser{
		{Name: "alice", Password: "pw-a"},
		{Name: "bob", Password: "pw-b"},
	})

	// Remove the first user, add a new last one: every remaining position
	// shifts if the table were list-indexed.
	if err := in.UpdateUsers([]option.ZeroUser{
		{Name: "bob", Password: "pw-b"},
		{Name: "carol", Password: "pw-c"},
	}); err != nil {
		t.Fatalf("in-place update: %v", err)
	}

	in.newConnection(auth.ContextWithUser(context.Background(), "carol"), nil, adapter.InboundContext{}, nil)
	if router.user != "carol" {
		t.Errorf("connection attributed to %q, want carol", router.user)
	}

	// A duplicate name is refused by the service and must leave the table it
	// had: the handler still resolves carol.
	if err := in.UpdateUsers([]option.ZeroUser{
		{Name: "bob", Password: "pw-b"},
		{Name: "bob", Password: "pw-c"},
	}); err == nil {
		t.Error("a duplicate user name was accepted")
	}
	in.newConnection(auth.ContextWithUser(context.Background(), "carol"), nil, adapter.InboundContext{}, nil)
	if router.user != "carol" {
		t.Errorf("after a refused update, connection attributed to %q, want carol", router.user)
	}

	// Emptying the table, and a kick for a user the registry never saw, must
	// not panic.
	if err := in.UpdateUsers(nil); err != nil {
		t.Fatalf("clearing users: %v", err)
	}
	if got := in.KickUser("carol"); got.Cut != 0 {
		t.Errorf("KickUser cut %d sessions of an unknown user", got.Cut)
	}
}
