package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_writeHead(t *testing.T) {
	cases := []struct {
		name   string
		index  string
		page   Page
		want   string
		wantOK bool
	}{
		{name: "upper-case tags",
			index: `<HTML><HEAD><TITLE>Site</TITLE><META NAME="description" CONTENT="old"></HEAD><BODY></BODY></HTML>`,
			page:  Page{Title: "Note", Description: "new"},
			want: `<HTML><HEAD><TITLE>Note</TITLE><meta name="description" content="new"><meta property="og:title" content="Note">` +
				`<meta property="og:description" content="new"><meta name="twitter:card" content="summary"></HEAD><BODY></BODY></HTML>`,
			wantOK: true},
		{name: "metas with single quotes",
			index: `<head><meta name='description' content='old'><title>Site</title></head>`,
			page:  Page{Description: "new"},
			want: `<head><title>Site</title><meta name="description" content="new"><meta property="og:description" content="new">` +
				`<meta name="twitter:card" content="summary"></head>`,
			wantOK: true},
		{name: "metas without quotes",
			index: `<head><meta name=description content=old><title>Site</title></head>`,
			page:  Page{Description: "new"},
			want: `<head><title>Site</title><meta name="description" content="new"><meta property="og:description" content="new">` +
				`<meta name="twitter:card" content="summary"></head>`,
			wantOK: true},
		{name: "metas over several lines",
			index: "<head>\n<meta\n  name=\"description\"\n  content=\"old\"\n>\n<title>Site</title></head>",
			page:  Page{Description: "new"},
			want: "<head>\n\n<title>Site</title><meta name=\"description\" content=\"new\"><meta property=\"og:description\" content=\"new\">" +
				`<meta name="twitter:card" content="summary"></head>`,
			wantOK: true},
		{name: "a greater-than sign in a quoted value",
			index: `<head><meta name="description" content="a > b"><title>Site</title></head>`,
			page:  Page{Description: "new"},
			want: `<head><title>Site</title><meta name="description" content="new"><meta property="og:description" content="new">` +
				`<meta name="twitter:card" content="summary"></head>`,
			wantOK: true},
		{name: "a value holding name= is no name",
			index: `<head><meta content="set name=description here" property="og:site_name"></head>`,
			page:  Page{Description: "new"},
			want: `<head><meta content="set name=description here" property="og:site_name"><meta name="description" content="new">` +
				`<meta property="og:description" content="new"><meta name="twitter:card" content="summary"></head>`,
			wantOK: true},
		{name: "a name after a value holding name=",
			index: `<head><meta content="a name=other b" name="description"></head>`,
			page:  Page{Description: "new"},
			want: `<head><meta name="description" content="new"><meta property="og:description" content="new">` +
				`<meta name="twitter:card" content="summary"></head>`,
			wantOK: true},
		{name: "the body after the head is never touched",
			index: `<head><title>Site</title></head><body><svg><title>icon</title></svg><meta name="description" content="x"></body>`,
			page:  Page{Title: "Note"},
			want: `<head><title>Note</title><meta property="og:title" content="Note"><meta name="twitter:card" content="summary"></head>` +
				`<body><svg><title>icon</title></svg><meta name="description" content="x"></body>`,
			wantOK: true},
		{name: "an index without a title gains one",
			index:  `<head></head>`,
			page:   Page{Title: "Note"},
			want:   `<head><title>Note</title><meta property="og:title" content="Note"><meta name="twitter:card" content="summary"></head>`,
			wantOK: true},
		{name: "an empty page leaves the index",
			index:  `<head><title>Site</title><meta name="description" content="x"></head>`,
			page:   Page{},
			want:   `<head><title>Site</title><meta name="description" content="x"></head>`,
			wantOK: true},
		{name: "an image gets the large card",
			index:  `<head></head>`,
			page:   Page{Image: "https://x/y.png"},
			want:   `<head><meta property="og:image" content="https://x/y.png"><meta name="twitter:card" content="summary_large_image"></head>`,
			wantOK: true},
		{name: "an index without a head end is returned as it is",
			index:  `<html><title>Site</title></html>`,
			page:   Page{Title: "Note"},
			want:   `<html><title>Site</title></html>`,
			wantOK: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			written, ok := writeHead([]byte(c.index), c.page)

			assert.Equal(t, c.wantOK, ok)
			assert.Equal(t, c.want, string(written))
		})
	}
}
