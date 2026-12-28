package files

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	maxAddressLength = 2048
	// youtubePlaylist is as long as the id of a video.
	youtubePlaylist = "/embed/videoseries"

	typeVideoLink = schema.LinkFamily + "video"
	typeImageLink = schema.LinkFamily + "image"
	typePageLink  = schema.LinkFamily + "page"
)

var (
	videoExtensions = []string{".mp4", ".webm", ".mov", ".m4v", ".ogv", ".m3u8", ".mpd"}
	imageExtensions = []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".avif", ".svg"}

	// The addresses naming one video of a host; the generated client reads the same ones.
	youtubeID        = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	youtubePath      = regexp.MustCompile(`^/(?:shorts|live|embed)/[A-Za-z0-9_-]{11}/?$`)
	youtuBePath      = regexp.MustCompile(`^/[A-Za-z0-9_-]{11}/?$`)
	vimeoPath        = regexp.MustCompile(`^/(?:video/|channels/[^/]+/|groups/[^/]+/videos/)?[0-9]+(?:/[0-9a-f]+)?/?$`)
	dailymotionID    = regexp.MustCompile(`^[A-Za-z0-9]+$`)
	dailymotionPath  = regexp.MustCompile(`^/(?:embed/)?video/[A-Za-z0-9]+(?:_[^/]*)?/?$`)
	dailymotionShort = regexp.MustCompile(`^/[A-Za-z0-9]+/?$`)
)

// ReadLink reads the address of a link, which is never called, and tells its type from it.
func ReadLink(address string) (store.Link, *schema.Problem) {
	refused := func(code string, params map[string]any) (store.Link, *schema.Problem) {
		return store.Link{}, &schema.Problem{Path: schema.FileURL, Code: code, Params: params}
	}
	switch {
	case address == "":
		return refused(schema.CodeRequired, nil)
	case utf8.RuneCountInString(address) > maxAddressLength:
		return refused(schema.CodeMax, map[string]any{"max": maxAddressLength})
	case !utf8.ValidString(address) || strings.ContainsFunc(address, blankOrControl):
		return refused(schema.CodePattern, nil)
	}
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.Hostname() == "" ||
		parsed.User != nil {
		return refused(schema.CodePattern, nil)
	}
	return store.Link{URL: address, Type: linkType(parsed)}, nil
}

func blankOrControl(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r)
}

func linkType(address *url.URL) string {
	extension := strings.ToLower(path.Ext(address.Path))
	switch {
	case namesVideo(address) || slices.Contains(videoExtensions, extension):
		return typeVideoLink
	case slices.Contains(imageExtensions, extension):
		return typeImageLink
	default:
		return typePageLink
	}
}

// namesVideo reports whether the address is that of one video of a known host.
func namesVideo(address *url.URL) bool {
	host := strings.TrimSuffix(strings.ToLower(address.Hostname()), ".")
	on := func(domain string) bool { return host == domain || strings.HasSuffix(host, "."+domain) }
	at := address.Path
	switch {
	case on("youtu.be"):
		return youtuBePath.MatchString(at)
	case on("youtube.com") || on("youtube-nocookie.com"):
		if at == "/watch" {
			return youtubeID.MatchString(address.Query().Get("v"))
		}
		return youtubePath.MatchString(at) && !strings.HasPrefix(at, youtubePlaylist)
	case on("vimeo.com"):
		return vimeoPath.MatchString(at)
	case on("dai.ly"):
		return dailymotionShort.MatchString(at)
	case on("dailymotion.com"):
		if at == "/player.html" {
			return dailymotionID.MatchString(address.Query().Get("video"))
		}
		return dailymotionPath.MatchString(at)
	default:
		return false
	}
}
