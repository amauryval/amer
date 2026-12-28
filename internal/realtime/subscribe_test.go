package realtime

import (
	"slices"
	"testing"

	"github.com/amauryval/amer/internal/rules"
)

func Test_Hub_subscribe(t *testing.T) {
	const invalid = `{"type":"refused","code":"invalid"}`
	cases := []struct {
		name    string
		message string
		want    string
	}{
		{name: "absent table", message: setupSubscribe("x"), want: `{"type":"refused","code":"not_found","params":{"table":"x"}}`},
		{name: "table with realtime off", message: setupSubscribe("c"), want: `{"type":"refused","code":"not_found","params":{"table":"c"}}`},
		{name: "undeclared channel", message: `{"type":"subscribe","channels":["x"]}`, want: `{"type":"refused","code":"not_found","params":{"channel":"x"}}`},
		{name: "text not JSON", message: "not json", want: invalid},
		{name: "unknown type", message: `{"type":"ping"}`, want: invalid},
		{name: "unknown key", message: `{"type":"subscribe","tables":["b"],"extra":1}`, want: invalid},
		{name: "wrong type of value", message: `{"type":"subscribe","tables":"b"}`, want: invalid},
		{name: "101 names", message: setupSubscribe(slices.Repeat([]string{"b"}, 101)...), want: invalid},
		{name: "100 names accepted", message: setupSubscribe(slices.Repeat([]string{"b"}, 100)...), want: `{"type":"subscribed"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))
			conn := setupDial(t, setupServer(t, hub, Session{Who: reader}))
			sendMessage(t, conn, setupSubscribe("a"))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			sendMessage(t, conn, c.message)
			expectMessage(t, conn, c.want)

			hub.Written(map[string]bool{"a": true})
			sendMessage(t, conn, setupSubscribe("b"))
			expectMessage(t, conn, `{"type":"subscribed"}`)
			hub.Written(map[string]bool{"b": true})
			expectMessage(t, conn, `{"type":"changed","table":"b"}`)
		})
	}
}

func Test_Hub_subscribe_channels(t *testing.T) {
	const subscribed = `{"type":"subscribed"}`
	writer := rules.Who{ID: "u2", Roles: []string{"writer"}}
	upper := rules.Who{ID: "u3", Roles: []string{"READER"}}
	cases := []struct {
		name    string
		who     rules.Who
		message string
		want    string
	}{
		{name: "visitor follows a public channel", message: setupSubscribeChannels("news"), want: subscribed},
		{name: "visitor does not follow a channel of roles", message: setupSubscribeChannels("team"), want: `{"type":"refused","code":"not_found","params":{"channel":"team"}}`},
		{name: "holder of the role follows its channel", who: reader, message: setupSubscribeChannels("team"), want: subscribed},
		{name: "role named in another case is held", who: upper, message: setupSubscribeChannels("team"), want: subscribed},
		{name: "other role does not follow a channel of roles", who: writer, message: setupSubscribeChannels("team"), want: `{"type":"refused","code":"not_found","params":{"channel":"team"}}`},
		{name: "reader does not follow the administrator's channel", who: reader, message: setupSubscribeChannels("admins"), want: `{"type":"refused","code":"not_found","params":{"channel":"admins"}}`},
		{name: "administrator follows the administrator's channel", who: admin, message: setupSubscribeChannels("admins"), want: subscribed},
		{name: "administrator follows a channel of roles", who: admin, message: setupSubscribeChannels("team"), want: subscribed},
		{name: "first absent channel is named", who: admin, message: `{"type":"subscribe","channels":["zz","yy"]}`, want: `{"type":"refused","code":"not_found","params":{"channel":"zz"}}`},
		{name: "absent table is named before an absent channel", who: admin, message: `{"type":"subscribe","tables":["x"],"channels":["y"]}`, want: `{"type":"refused","code":"not_found","params":{"table":"x"}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupSchema()))
			conn := setupDial(t, setupServer(t, hub, Session{Who: c.who}))

			sendMessage(t, conn, c.message)
			expectMessage(t, conn, c.want)
		})
	}
}

func Test_Hub_subscribe_replaces(t *testing.T) {
	hub := setupHub(t, fixed(setupSchema()))
	conn := setupDial(t, setupServer(t, hub, Session{Who: admin}))
	sendMessage(t, conn, setupSubscribe("a"))
	expectMessage(t, conn, `{"type":"subscribed"}`)
	sendMessage(t, conn, setupSubscribe("b"))
	expectMessage(t, conn, `{"type":"subscribed"}`)

	hub.Written(map[string]bool{"a": true, "b": true})
	expectMessage(t, conn, `{"type":"changed","table":"b"}`)
}
