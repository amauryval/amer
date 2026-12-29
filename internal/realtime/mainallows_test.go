package realtime

import (
	"testing"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

func setupMainAllowing(allows map[string][]string) *schema.Schema {
	s := setupVersionedAt(0, "posts")
	for name, operations := range allows {
		s.Tables[name].Allows = operations
	}
	return s
}

func setupShopHistory(api string) *schema.Schema {
	content := setupShopContent(schema.Operations())
	s := setupVersioned("posts")
	s.APIs = map[string][]schema.Version{api: {
		{Name: "v1", VersionContent: content},
		{Name: "v2", VersionContent: content},
	}}
	return s
}

func Test_Hub_allowsSubscribe(t *testing.T) {
	refused := `{"type":"refused","code":"not_found","params":{"table":"notes"}}`
	cases := []struct {
		name    string
		who     rules.Who
		version string
		message string
		want    string
	}{
		{name: "table without read refused", who: admin, message: setupSubscribe("notes"), want: refused},
		{name: "table without read refused at the current version", who: admin, version: "v1",
			message: setupSubscribe("notes"), want: refused},
		{name: "table without read refused to a visitor", message: setupSubscribe("notes"), want: refused},
		{name: "read alone followed", who: admin, message: setupSubscribe("posts"), want: `{"type":"subscribed"}`},
		{name: "read alone followed at the current version", who: admin, version: "v1",
			message: setupSubscribe("posts"), want: `{"type":"subscribed"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupMainAllowing(map[string][]string{
				"posts": {schema.OpRead}, "notes": {schema.OpCreate},
			})))
			conn := setupDial(t, setupServer(t, hub, Session{Who: c.who, Version: c.version}))

			sendMessage(t, conn, c.message)
			expectMessage(t, conn, c.want)
		})
	}
}

func Test_Hub_allowsLost(t *testing.T) {
	cases := []struct {
		name    string
		version string
	}{
		{name: "without version"},
		{name: "at the current version", version: "v1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			current, change := setupLive(setupMainAllowing(nil))
			hub := setupHub(t, current)
			conn := setupDial(t, setupServer(t, hub, Session{Who: admin, Version: c.version}))
			sendMessage(t, conn, setupSubscribe("posts", "notes"))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			change(setupMainAllowing(map[string][]string{"posts": {schema.OpCreate}}))
			hub.Changed([]string{"posts"})
			expectMessage(t, conn, setupChangedMessage("posts"))

			hub.Written(map[string]bool{"posts": true})
			hub.Written(map[string]bool{"notes": true})
			expectMessage(t, conn, setupChangedMessage("notes"))
		})
	}
}

func Test_Hub_allowsOff(t *testing.T) {
	s := setupMainAllowing(map[string][]string{"notes": {schema.OpCreate}})
	s.Tables["notes"].API = false
	hub := setupHub(t, fixed(s))
	conn := setupDial(t, setupServer(t, hub, Session{Who: admin}))
	sendMessage(t, conn, setupSubscribe("notes"))
	expectMessage(t, conn, `{"type":"subscribed"}`)

	hub.Written(map[string]bool{"notes": true})
	expectMessage(t, conn, setupChangedMessage("notes"))
}

func Test_Hub_apiRenamed(t *testing.T) {
	cases := []struct {
		name    string
		version string
	}{
		{name: "current version"},
		{name: "frozen version", version: "v1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			current, change := setupLive(setupShopHistory("shop"))
			hub := setupHub(t, current)
			conn := setupDial(t, setupServer(t, hub, Session{Who: admin, API: "shop", Version: c.version}))
			sendMessage(t, conn, setupSubscribe("a"))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			change(setupShopHistory("store"))
			hub.Changed(nil)

			closed := expectClose(t, conn)
			assert.Equal(t, websocket.StatusGoingAway, closed.Code)
			assert.Equal(t, "version", closed.Reason)
		})
	}
}
