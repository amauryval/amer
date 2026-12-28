package realtime

import (
	"slices"
	"testing"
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
		{name: "any channel", message: `{"type":"subscribe","channels":["news"]}`, want: `{"type":"refused","code":"not_found","params":{"channel":"news"}}`},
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
