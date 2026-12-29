package realtime

import (
	"encoding/json"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const (
	typeSubscribe  = "subscribe"
	typeSubscribed = "subscribed"
	typeRefused    = "refused"
	typeChanged    = "changed"
	typeMessage    = "message"

	codeInvalid  = "invalid"
	codeNotFound = "not_found"

	maxFollowed = 100
)

// message is what the server sends.
type message struct {
	Type    string          `json:"type"`
	Table   string          `json:"table,omitempty"`
	Channel string          `json:"channel,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"` // "null" is written, none is not
	Code    string          `json:"code,omitempty"`
	Params  map[string]any  `json:"params,omitempty"`
}

// subscription is what a client asks to follow.
type subscription struct {
	tables, channels []string
}

// parseSubscribe reads a subscribe message, false when it is not understood.
func parseSubscribe(data []byte) (subscription, bool) {
	var asked subscription
	var keys map[string]json.RawMessage
	if json.Unmarshal(data, &keys) != nil {
		return asked, false
	}
	var kind string
	targets := map[string]any{"type": &kind, "tables": &asked.tables, "channels": &asked.channels}
	for key, raw := range keys {
		target, known := targets[key]
		if !known || json.Unmarshal(raw, target) != nil {
			return asked, false
		}
	}
	return asked, kind == typeSubscribe && len(asked.tables)+len(asked.channels) <= maxFollowed
}

// refusalOf names the first table or channel absent for who, nil when all may be followed.
func refusalOf(s *schema.Schema, channels map[string]Channel, who rules.Who, api, version string,
	asked subscription,
) *message {
	absent := func(key, name string) *message {
		return &message{Type: typeRefused, Code: codeNotFound, Params: map[string]any{key: name}}
	}
	for _, table := range asked.tables {
		real, known := realName(s, api, version, table)
		if may, _ := rules.Follows(s, real, who); !known || !may {
			return absent("table", table)
		}
	}
	for _, name := range asked.channels {
		if channel, declared := channels[name]; !declared || !channel.OpenTo(who) {
			return absent("channel", name)
		}
	}
	return nil
}

// subscribe replaces what the connection follows, judging again if the schema changes meanwhile.
func (h *Hub) subscribe(c *connection, data []byte) {
	asked, understood := parseSubscribe(data)
	if !understood {
		c.refuse(message{Type: typeRefused, Code: codeInvalid})
		return
	}
	for {
		judged := h.current()
		if refusal := refusalOf(judged, h.channels, c.who, c.api, c.version, asked); refusal != nil {
			c.refuse(*refusal)
			return
		}
		if c.follow(judged, h.current, asked) {
			return
		}
	}
}
