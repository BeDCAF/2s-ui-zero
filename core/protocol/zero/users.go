package zero

import (
	"github.com/shenaba/2s-ui/core/usersession"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common"
)

// UpdateUsers swaps the user table of a running inbound and cuts the multiplex
// sessions of everyone who just left it -- see the note in vless/users.go. Zero
// authenticates per connection, so the table alone already shuts a removed user
// out of new ones; only a multiplex carrier it already authenticated has to be
// cut, which is why the session registry tracks exactly that. The update is
// applied before the sessions are cut, so a rejected table (a duplicate name or
// password) leaves the inbound as it was.
func (h *Inbound) UpdateUsers(users []option.ZeroUser) error {
	err := h.service.UpdateUsers(
		common.Map(users, func(it option.ZeroUser) string {
			return it.Name
		}),
		common.Map(users, func(it option.ZeroUser) string {
			return it.Password
		}),
	)
	if err != nil {
		return err
	}

	// Unclosable is deliberately not checked: a zero mux carrier is a net.Conn
	// and is cut outright, so a removed user never costs this inbound the
	// rebuild a QUIC one does. The only thing that can be counted here is a
	// packet conn addressed to the mux destination -- not a carrier, and not
	// worth disconnecting everyone else for.
	h.sessions().CloseUsers(usersession.KeepSet(common.Map(users, func(it option.ZeroUser) string {
		return it.Name
	})))
	return nil
}

func withUserSessions(router adapter.ConnectionRouterEx) adapter.ConnectionRouterEx {
	return usersession.WrapRouterEx(router, usersession.TrackMuxCarrier)
}

func (h *Inbound) sessions() *usersession.Registry {
	return h.router.(*usersession.RouterEx).Registry()
}

func (h *Inbound) KickUser(user string) usersession.Result {
	return h.sessions().KickUserSessions(user)
}
