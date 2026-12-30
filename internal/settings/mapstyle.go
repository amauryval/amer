package settings

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/amauryval/amer/internal/schema"
)

const (
	defaultMapStyle = "https://tiles.openfreemap.org/styles/liberty"
	maxMapStyle     = 2000
	mapStylePattern = `^(https://[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)*\.?(:[0-9]{1,5})?([/?#]\S*)?)?$`
)

// hostForm is what a source of a content policy takes as host and port, which leaves no way to add
// a source or a directive to it.
var hostForm = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)*\.?(:[0-9]{1,5})?$`)

// MapOrigin is the origin of the background of the maps, "" for none.
func (v Values) MapOrigin() string {
	address, ok := mapAddress(v.MapStyle)
	if !ok {
		return ""
	}
	return address.Scheme + "://" + address.Host
}

// mapAddress reads an https address with a host and no user, false for anything else.
func mapAddress(text string) (*url.URL, bool) {
	unwritable := func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }
	if utf8.RuneCountInString(text) > maxMapStyle || strings.ContainsFunc(text, unwritable) {
		return nil, false
	}
	address, err := url.Parse(text)
	if err != nil || address.Scheme != "https" || address.User != nil || !hostForm.MatchString(address.Host) {
		return nil, false
	}
	return address, true
}

func setMapStyle(v *Values, given any, p *schema.Problems) {
	text, ok := given.(string)
	if !ok {
		wrongType(MapStyleName, "string", p)
		return
	}
	if _, ok := mapAddress(text); !ok && text != "" {
		p.Add(MapStyleName, schema.CodePattern, map[string]any{"pattern": mapStylePattern})
		return
	}
	v.MapStyle = text
}
