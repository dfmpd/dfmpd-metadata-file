// SPDX-FileCopyrightText: 2026 dot-1245
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"
	"encoding/json"
	"github.com/dfmpd/dfmpd-metadata-file/internal/flac"
	"github.com/dfmpd/dfmpd-sdk/metadata"
	"github.com/dfmpd/dfmpd-sdk/protocol"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	e := protocol.Serve(ctx, os.Stdin, os.Stdout, "dfmpd-metadata-file", func(_ context.Context, raw json.RawMessage) (*protocol.Backend, error) {
		if protocol.Decode(raw, &struct{}{}) != nil {
			return nil, &protocol.Error{Code: protocol.InvalidInput, Message: "invalid settings"}
		}
		client := flac.New()
		b := &protocol.Backend{Close: client.Close}
		metadata.RegisterInspector(b, client)
		return b, nil
	})
	if e != nil {
		os.Exit(1)
	}
}
