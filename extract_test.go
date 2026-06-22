package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

func TestIsDisallowedAddr(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want bool
	}{
		{name: "public IPv4", addr: "8.8.8.8", want: false},
		{name: "public IPv6", addr: "2001:4860:4860::8888", want: false},

		{name: "loopback IPv4", addr: "127.0.0.1", want: true},
		{name: "loopback IPv6", addr: "::1", want: true},

		{name: "private 10/8", addr: "10.0.0.1", want: true},
		{name: "private 192.168/16", addr: "192.168.1.1", want: true},
		{name: "private 172.16/12", addr: "172.16.0.1", want: true},
		{name: "IPv6 ULA", addr: "fc00::1", want: true},

		{name: "link-local IPv4", addr: "169.254.1.1", want: true},
		{name: "link-local IPv6", addr: "fe80::1", want: true},

		{name: "unspecified IPv4", addr: "0.0.0.0", want: true},
		{name: "unspecified IPv6", addr: "::", want: true},

		{name: "multicast IPv4", addr: "224.0.0.1", want: true},
		{name: "multicast IPv6", addr: "ff02::1", want: true},

		{name: "IPv4-mapped loopback", addr: "::ffff:127.0.0.1", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr := netip.MustParseAddr(tt.addr).Unmap()
			if got := isDisallowedAddr(addr); got != tt.want {
				t.Errorf("isDisallowedAddr(%s) = %v, want %v", tt.addr, got, tt.want)
			}
		})
	}
}

func TestParseMetaTags(t *testing.T) {
	base := mustParseURL(t, "https://example.com/articles/post")

	tests := []struct {
		name      string
		html      string
		wantTitle string
		wantImage string
	}{
		{
			name:      "title only",
			html:      `<html><head><title>Hello World</title></head></html>`,
			wantTitle: "Hello World",
			wantImage: "",
		},
		{
			name: "twitter:image wins over og:image",
			html: `<head>
				<meta property="og:image" content="https://cdn.example.com/og.png">
				<meta name="twitter:image" content="https://cdn.example.com/twitter.png">
			</head>`,
			wantImage: "https://cdn.example.com/twitter.png",
		},
		{
			name: "og:image fallback when no twitter image",
			html: `<head>
				<meta property="og:image" content="https://cdn.example.com/og.png">
			</head>`,
			wantImage: "https://cdn.example.com/og.png",
		},
		{
			name: "twitter:image:src fallback",
			html: `<head>
				<meta name="twitter:image:src" content="https://cdn.example.com/src.png">
				<meta property="og:image" content="https://cdn.example.com/og.png">
			</head>`,
			wantImage: "https://cdn.example.com/src.png",
		},
		{
			name: "meta name=image lowest priority",
			html: `<head>
				<meta name="image" content="https://cdn.example.com/plain.png">
			</head>`,
			wantImage: "https://cdn.example.com/plain.png",
		},
		{
			name: "property attribute on twitter:image",
			html: `<head>
				<meta property="twitter:image" content="https://cdn.example.com/twitter.png">
			</head>`,
			wantImage: "https://cdn.example.com/twitter.png",
		},
		{
			name:      "relative image resolved against base",
			html:      `<head><meta property="og:image" content="/images/cover.png"></head>`,
			wantImage: "https://example.com/images/cover.png",
		},
		{
			name:      "relative image without leading slash",
			html:      `<head><meta property="og:image" content="cover.png"></head>`,
			wantImage: "https://example.com/articles/cover.png",
		},
		{
			name: "title and image together",
			html: `<head>
				<title>My Page</title>
				<meta name="twitter:image" content="https://cdn.example.com/twitter.png">
			</head>`,
			wantTitle: "My Page",
			wantImage: "https://cdn.example.com/twitter.png",
		},
		{
			name:      "missing tags yield empty results",
			html:      `<html><body><p>No metadata here.</p></body></html>`,
			wantTitle: "",
			wantImage: "",
		},
		{
			name:      "title is trimmed",
			html:      "<head><title>  Spaced Title  </title></head>",
			wantTitle: "Spaced Title",
		},
		{
			name: "meta without content is ignored",
			html: `<head>
				<meta property="og:image">
				<meta name="image" content="https://cdn.example.com/plain.png">
			</head>`,
			wantImage: "https://cdn.example.com/plain.png",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, image := parseMetaTags(strings.NewReader(tt.html), base)
			if title != tt.wantTitle {
				t.Errorf("title = %q, want %q", title, tt.wantTitle)
			}
			if image != tt.wantImage {
				t.Errorf("image = %q, want %q", image, tt.wantImage)
			}
		})
	}
}

func TestFetchMetaTagsBlocksLoopback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "<title>should not be reached</title>")
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse test server url: %v", err)
	}

	if _, _, err := fetchMetaTags(context.Background(), u); !errors.Is(err, errBlockedAddress) {
		t.Fatalf("fetchMetaTags(%s) error = %v, want errBlockedAddress", srv.URL, err)
	}
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse url %q: %v", raw, err)
	}
	return u
}
