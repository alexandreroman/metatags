package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"golang.org/x/net/html"
)

const (
	// maxBodyBytes bounds how much of an upstream response we read, to avoid
	// being abused by very large or never-ending pages.
	maxBodyBytes = 2 << 20 // 2 MiB

	userAgent = "metatags/1.0 (+https://github.com/alexandreroman/metatags)"
)

// errBlockedAddress is returned when an upstream fetch resolves to a network
// address we refuse to connect to (loopback, private, link-local, etc.). It is
// a sentinel so callers can detect SSRF rejections via errors.Is, even through
// the *url.Error / *net.OpError wrapping that net/http adds.
var errBlockedAddress = errors.New("address is not allowed")

// httpClient is shared across all upstream fetches so connections are reused.
// Its transport vets every dialed connection (see ssrfSafeTransport) to block
// requests to internal hosts, including ones reached through DNS rebinding or
// HTTP redirects.
var httpClient = &http.Client{
	Timeout:   10 * time.Second,
	Transport: ssrfSafeTransport(),
}

// ssrfSafeTransport builds an *http.Transport whose dialer rejects connections
// to disallowed IPs. The Control callback runs after DNS resolution for every
// new connection, so it also guards against redirects to internal hosts.
func ssrfSafeTransport() *http.Transport {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			addr, err := netip.ParseAddr(host)
			if err != nil {
				return err
			}
			// Normalize IPv4-mapped IPv6 (e.g. ::ffff:127.0.0.1) so the
			// classifier sees the underlying IPv4 address.
			addr = addr.Unmap()
			if isDisallowedAddr(addr) {
				return fmt.Errorf("%w: %s", errBlockedAddress, addr)
			}
			return nil
		},
	}
	return &http.Transport{DialContext: dialer.DialContext}
}

// isDisallowedAddr reports whether addr belongs to a network range we refuse to
// connect to: loopback, private (RFC1918 / IPv6 ULA), link-local (unicast and
// multicast), multicast, interface-local multicast, or the unspecified address.
// It is pure so it can be unit-tested without touching the network.
func isDisallowedAddr(addr netip.Addr) bool {
	return addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsInterfaceLocalMulticast() ||
		addr.IsUnspecified()
}

// metaImageKeys lists the meta tag identifiers we look for, in priority order.
// The page's first match wins.
var metaImageKeys = []string{
	"twitter:image",
	"twitter:image:src",
	"og:image",
	"image",
}

// fetchMetaTags downloads pageURL and extracts its title and image metadata.
// The returned image URL, when present, is resolved against pageURL.
func fetchMetaTags(ctx context.Context, pageURL *url.URL) (title, image string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL.String(), nil)
	if err != nil {
		return "", "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("fetch %s: %w", pageURL, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("fetch %s: unexpected status %d", pageURL, resp.StatusCode)
	}

	body := io.LimitReader(resp.Body, maxBodyBytes)
	title, image = parseMetaTags(body, pageURL)
	return title, image, nil
}

// parseMetaTags streams HTML from r and returns the page title and image URL.
// The image, if found, is resolved against base. It is a pure function with no
// network access, which keeps it easy to unit-test.
func parseMetaTags(r io.Reader, base *url.URL) (title, image string) {
	z := html.NewTokenizer(r)

	// Track the best image we have seen so far by its priority (lower is
	// better). bestImagePriority starts past the end of metaImageKeys.
	bestImagePriority := len(metaImageKeys)
	inTitle := false

	// considerMeta updates the best image when tok is a higher-priority
	// <meta> image tag. It handles both start and self-closing meta tokens.
	considerMeta := func(tok html.Token) {
		if key, content, ok := metaKeyContent(tok); ok {
			if p := imagePriority(key); p < bestImagePriority {
				bestImagePriority = p
				image = content
			}
		}
	}

	for {
		switch z.Next() {
		case html.ErrorToken:
			// Reached EOF or hit a read/parse error; return what we have.
			return title, resolveImage(image, base)

		case html.StartTagToken:
			tok := z.Token()
			switch tok.Data {
			case "title":
				// Capture only the first title; read its text on the
				// following TextToken so the token stays visible to the
				// loop's end-tag handling.
				inTitle = title == ""
			case "meta":
				considerMeta(tok)
			}

		case html.SelfClosingTagToken:
			if tok := z.Token(); tok.Data == "meta" {
				considerMeta(tok)
			}

		case html.TextToken:
			if inTitle {
				title = strings.TrimSpace(z.Token().Data)
				inTitle = false
			}

		case html.EndTagToken:
			switch z.Token().Data {
			case "title":
				inTitle = false
			case "head":
				// Metadata lives in <head>; once it closes there is no
				// reason to keep scanning the body.
				return title, resolveImage(image, base)
			}
		}

		if title != "" && bestImagePriority == 0 {
			return title, resolveImage(image, base)
		}
	}
}

// metaKeyContent returns the identifier (from name or property) and content of
// a <meta> token. ok is false when either attribute is missing or empty.
func metaKeyContent(tok html.Token) (key, content string, ok bool) {
	for _, a := range tok.Attr {
		switch a.Key {
		case "name", "property":
			key = a.Val
		case "content":
			content = a.Val
		}
	}
	if key == "" || content == "" {
		return "", "", false
	}
	return key, content, true
}

// imagePriority returns the index of key in metaImageKeys, or len(metaImageKeys)
// when key is not an image meta tag we care about.
func imagePriority(key string) int {
	for i, k := range metaImageKeys {
		if k == key {
			return i
		}
	}
	return len(metaImageKeys)
}

// resolveImage turns a possibly-relative image reference into an absolute URL
// against base. An empty or unparseable image is returned unchanged.
func resolveImage(image string, base *url.URL) string {
	if image == "" || base == nil {
		return image
	}
	ref, err := url.Parse(image)
	if err != nil {
		return image
	}
	return base.ResolveReference(ref).String()
}
