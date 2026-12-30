// SPDX-FileCopyrightText: 2026 dot-1245
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package flac inspects original FLAC metadata independently of any Playback.
package flac

import (
	"context"
	"github.com/dfmpd/dfmpd-sdk/metadata"
	"github.com/dfmpd/dfmpd-sdk/protocol"
	"io"
	"net/http"
	"time"
)

type Client struct {
	http      *http.Client
	transport *http.Transport
	slots     chan struct{}
}

func New() *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &Client{transport: transport, http: &http.Client{Transport: transport, Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, slots: make(chan struct{}, 2)}
}
func (c *Client) Close(context.Context) error { c.transport.CloseIdleConnections(); return nil }
func (c *Client) Inspect(ctx context.Context, q metadata.Inspection) (metadata.Document, error) {
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return metadata.Document{}, ctx.Err()
	}
	req, e := http.NewRequestWithContext(ctx, "GET", q.ResourceURL, nil)
	if e != nil {
		return metadata.Document{}, unavailable()
	}
	r, e := c.http.Do(req)
	if e != nil {
		if ctx.Err() != nil {
			return metadata.Document{}, ctx.Err()
		}
		return metadata.Document{}, unavailable()
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return metadata.Document{}, unavailable()
	}
	doc, e := Parse(io.LimitReader(r.Body, q.MaxBytes), q.Subject)
	if e != nil {
		return metadata.Document{}, e
	}
	return doc, nil
}
func unavailable() error {
	return &protocol.Error{Code: protocol.Unavailable, Message: "file inspection unavailable"}
}
