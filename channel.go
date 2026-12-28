package amer

// Channel carries the project's messages to the clients of /ws following it: anyone when Public, else
// those holding one of the Roles, and always the administrator.
type Channel struct {
	Name   string
	Public bool
	Roles  []string
}

// Send queues data, encoded in JSON, for those following the channel; it is safe from any goroutine
// and returns ErrClosed while the instance is not running. From a hook, send in After: a Before may
// still be undone. A client that lets more than 64 messages wait is disconnected: group those of a burst.
func (a *App) Send(channel string, data any) error {
	hub := a.hub.Load()
	if hub == nil {
		return ErrClosed
	}
	return hub.Send(channel, data)
}
