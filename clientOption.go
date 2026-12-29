package oembed

import (
	"net/http"

	"github.com/benpate/remote"
)

// ClientOption configures a Client during NewClient.
type ClientOption func(*Client)

// WithRegistry replaces the embedded provider registry, for callers that
// supply a fresher or custom providers.json.
func WithRegistry(registry Registry) ClientOption {
	return func(client *Client) {
		client.registry = registry
	}
}

// WithMaxWidth sets a default maxwidth parameter sent with every endpoint request.
func WithMaxWidth(maxWidth int) ClientOption {
	return func(client *Client) {
		client.maxWidth = maxWidth
	}
}

// WithMaxHeight sets a default maxheight parameter sent with every endpoint request.
func WithMaxHeight(maxHeight int) ClientOption {
	return func(client *Client) {
		client.maxHeight = maxHeight
	}
}

// WithAllowPrivateIPs controls whether fetches may reach non-public IP
// addresses (loopback, private, link-local). The default is FALSE, which
// guards against SSRF; set TRUE only for tests against loopback servers or
// intentional internal calls.
func WithAllowPrivateIPs(allow bool) ClientOption {
	return func(client *Client) {
		client.allowPrivateIPs = allow
	}
}

// WithMaxResponseSize sets the largest response, in bytes, that is read. A larger one is refused.
// A value below one restores DefaultMaxResponseSize.
func WithMaxResponseSize(bytes int64) ClientOption {
	return func(client *Client) {

		if bytes < 1 {
			client.maxResponseSize = DefaultMaxResponseSize
			return
		}

		client.maxResponseSize = bytes
	}
}

// WithUserAgent sets the User-Agent header sent with every request.
func WithUserAgent(userAgent string) ClientOption {
	return func(client *Client) {
		client.userAgent = userAgent
	}
}

// WithRemoteOptions adds remote.Options to every request, for the page and for the endpoint.
// An endpoint is often a third party, so never pass a credential that is meant for one host.
func WithRemoteOptions(options ...remote.Option) ClientOption {
	return func(client *Client) {
		client.remoteOptions = append(client.remoteOptions, options...)
	}
}

// WithRoundTripper wraps the SSRF-hardened base transport with caller-supplied
// middleware (caching, instrumentation, custom headers). The middleware
// receives the base transport as "next" and must delegate to it; the
// private-IP guard stays underneath.
func WithRoundTripper(wrap func(next http.RoundTripper) http.RoundTripper) ClientOption {
	return func(client *Client) {
		client.roundTripper = wrap
	}
}
