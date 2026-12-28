package files

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	typeVideo = "link/video"
	typeImage = "link/image"
	typePage  = "link/page"
)

func Test_ReadLink(t *testing.T) {
	cases := []struct {
		name    string
		address string
		want    string
	}{
		{name: "a watch page of YouTube", address: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", want: typeVideo},
		{name: "YouTube without subdomain", address: "https://youtube.com/watch?v=dQw4w9WgXcQ", want: typeVideo},
		{name: "YouTube on the mobile subdomain", address: "https://m.youtube.com/watch?v=dQw4w9WgXcQ", want: typeVideo},
		{name: "YouTube in upper case", address: "HTTPS://YouTube.com/watch?v=dQw4w9WgXcQ", want: typeVideo},
		{name: "a short link of YouTube", address: "https://youtu.be/dQw4w9WgXcQ", want: typeVideo},
		{name: "a short of YouTube", address: "https://www.youtube.com/shorts/dQw4w9WgXcQ", want: typeVideo},
		{name: "a live of YouTube", address: "https://www.youtube.com/live/dQw4w9WgXcQ", want: typeVideo},
		{name: "an embed of YouTube", address: "https://www.youtube.com/embed/dQw4w9WgXcQ", want: typeVideo},
		{name: "an embed without cookies", address: "https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ", want: typeVideo},
		{name: "a video of Vimeo", address: "https://vimeo.com/123", want: typeVideo},
		{name: "a private video of Vimeo", address: "https://vimeo.com/123/ab12", want: typeVideo},
		{name: "the player of Vimeo", address: "https://player.vimeo.com/video/123", want: typeVideo},
		{name: "a channel video of Vimeo", address: "https://vimeo.com/channels/x/5", want: typeVideo},
		{name: "a group video of Vimeo", address: "https://vimeo.com/groups/x/videos/5", want: typeVideo},
		{name: "a video of Dailymotion", address: "https://www.dailymotion.com/video/x7abc", want: typeVideo},
		{name: "a video of Dailymotion with a slug", address: "https://www.dailymotion.com/video/x7abc_slug", want: typeVideo},
		{name: "a short link of Dailymotion", address: "https://dai.ly/x7abc", want: typeVideo},
		{name: "the player of Dailymotion", address: "https://geo.dailymotion.com/player.html?video=x7abc", want: typeVideo},
		{name: "an mp4 file", address: "https://cdn.example.test/a.mp4", want: typeVideo},
		{name: "an mp4 file in upper case", address: "https://cdn.example.test/a.MP4", want: typeVideo},
		{name: "an m3u8 stream", address: "https://cdn.example.test/a.m3u8", want: typeVideo},
		{name: "an mpd stream", address: "https://cdn.example.test/a.mpd", want: typeVideo},
		{name: "an mp4 file with a query", address: "https://cdn.example.test/a.mp4?token=1", want: typeVideo},
		{name: "a jpg image", address: "https://cdn.example.test/a.jpg", want: typeImage},
		{name: "an svg image", address: "https://cdn.example.test/a.svg", want: typeImage},
		{name: "a channel of YouTube", address: "https://www.youtube.com/@chan", want: typePage},
		{name: "a playlist of YouTube", address: "https://www.youtube.com/embed/videoseries?list=x", want: typePage},
		{name: "a profile of Vimeo", address: "https://vimeo.com/someone", want: typePage},
		{name: "a host ending like YouTube", address: "https://notyoutube.com/watch?v=dQw4w9WgXcQ", want: typePage},
		{name: "a host starting like YouTube", address: "https://youtube.com.evil.test/watch?v=dQw4w9WgXcQ", want: typePage},
		{name: "an html page", address: "https://example.test/a.html", want: typePage},
		{name: "an address of 2048 characters", address: "https://a.b/" + strings.Repeat("a", 2036), want: typePage},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			link, problem := ReadLink(c.address)

			require.Nil(t, problem)
			assert.Equal(t, store.Link{URL: c.address, Type: c.want}, link)
		})
	}
}

func Test_ReadLink_refused(t *testing.T) {
	const base = "https://a.b/"
	cases := []struct {
		name    string
		address string
		want    *schema.Problem
	}{
		{name: "an empty address", address: "", want: &schema.Problem{Path: schema.FileURL, Code: schema.CodeRequired}},
		{name: "an address of 2049 characters", address: base + strings.Repeat("a", 2049-len(base)),
			want: &schema.Problem{Path: schema.FileURL, Code: schema.CodeMax, Params: map[string]any{"max": 2048}}},
		{name: "a blank address", address: " ", want: &schema.Problem{Path: schema.FileURL, Code: schema.CodePattern}},
		{name: "an address with a space", address: base + "a b", want: &schema.Problem{Path: schema.FileURL, Code: schema.CodePattern}},
		{name: "an address with a control character", address: base + "a\x01", want: &schema.Problem{Path: schema.FileURL, Code: schema.CodePattern}},
		{name: "an address that is no UTF-8", address: base + "\xff", want: &schema.Problem{Path: schema.FileURL, Code: schema.CodePattern}},
		{name: "an ftp address", address: "ftp://a.b", want: &schema.Problem{Path: schema.FileURL, Code: schema.CodePattern}},
		{name: "an address with a user", address: "https://u@a.b", want: &schema.Problem{Path: schema.FileURL, Code: schema.CodePattern}},
		{name: "an address without host", address: "https://", want: &schema.Problem{Path: schema.FileURL, Code: schema.CodePattern}},
		{name: "an opaque http address", address: "http:a", want: &schema.Problem{Path: schema.FileURL, Code: schema.CodePattern}},
		{name: "an address with a port and no host", address: "http://:80", want: &schema.Problem{Path: schema.FileURL, Code: schema.CodePattern}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, problem := ReadLink(c.address)

			assert.Equal(t, c.want, problem)
		})
	}
}
