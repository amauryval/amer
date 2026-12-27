package amer

import (
	"fmt"

	"github.com/amauryval/amer/internal/api"
)

// checkAccess refuses an administration without sign-in beyond the machine, unless accepted.
func (a *App) checkAccess() error {
	if api.IsLoopback(a.options.Host) {
		return nil
	}
	if !a.options.OpenAdmin {
		return fmt.Errorf("no sign-in on the non-loopback host %q: accept an open administration with -open-admin (OPEN_ADMIN)", a.options.Host)
	}
	a.options.Logger.Warn("No sign-in: anyone who reaches the port administers the instance", "host", a.options.Host)
	return nil
}
