// SPDX-FileCopyrightText: 2026 dot-1245
// SPDX-License-Identifier: AGPL-3.0-or-later

package flac

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"github.com/dfmpd/dfmpd-sdk/media"
	"github.com/dfmpd/dfmpd-sdk/metadata"
	"github.com/dfmpd/dfmpd-sdk/protocol"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

func invalid() error {
	return &protocol.Error{Code: protocol.InvalidInput, Message: "invalid embedded FLAC metadata"}
}
func Parse(input io.Reader, subject media.Reference) (metadata.Document, error) {
	d := metadata.Document{Subject: subject, Evaluated: []string{"basic", "credits", "chapters"}}
	var magic [4]byte
	if _, e := io.ReadFull(input, magic[:]); e != nil {
		return d, invalid()
	}
	if string(magic[:]) != "fLaC" {
		return d, &protocol.Error{Code: protocol.Unsupported, Message: "inspection format is not FLAC"}
	}
	tags := map[string][]string{}
	stream := false
	for blocks := 0; blocks < 256; blocks++ {
		var header [4]byte
		if _, e := io.ReadFull(input, header[:]); e != nil {
			return d, invalid()
		}
		size := int(header[1])<<16 | int(header[2])<<8 | int(header[3])
		kind := header[0] & 127
		if blocks == 0 && kind != 0 {
			return d, invalid()
		}
		switch kind {
		case 0:
			if stream || size != 34 {
				return d, invalid()
			}
			stream = true
			var data [34]byte
			if _, e := io.ReadFull(input, data[:]); e != nil {
				return d, invalid()
			}
			sample := binary.BigEndian.Uint64(data[10:18])
			rate := sample >> 44
			total := sample & ((1 << 36) - 1)
			if rate == 0 {
				return d, invalid()
			}
			if total > 0 {
				duration := float64(total) / float64(rate)
				d.DurationSeconds = &duration
			}
		case 4:
			if size > 4*1024*1024 {
				return d, invalid()
			}
			data := make([]byte, size)
			if _, e := io.ReadFull(input, data); e != nil {
				return d, invalid()
			}
			if e := comments(data, tags); e != nil {
				return d, e
			}
		default:
			if _, e := io.CopyN(io.Discard, input, int64(size)); e != nil {
				return d, invalid()
			}
		}
		if header[0]&128 != 0 {
			if !stream {
				return d, invalid()
			}
			if e := adoptTags(&d, tags); e != nil {
				return d, e
			}
			return d, nil
		}
	}
	return d, invalid()
}
func comments(data []byte, tags map[string][]string) error {
	reader := bytes.NewReader(data)
	read := func() (string, error) {
		var size uint32
		if binary.Read(reader, binary.LittleEndian, &size) != nil || uint64(size) > uint64(reader.Len()) || size > 1024*1024 {
			return "", invalid()
		}
		b := make([]byte, int(size))
		if _, e := io.ReadFull(reader, b); e != nil || !utf8.Valid(b) {
			return "", invalid()
		}
		return string(b), nil
	}
	if _, e := read(); e != nil {
		return e
	}
	var count uint32
	if binary.Read(reader, binary.LittleEndian, &count) != nil || count > 4096 {
		return invalid()
	}
	for range count {
		value, e := read()
		if e != nil {
			return e
		}
		key, value, ok := strings.Cut(value, "=")
		if !ok || key == "" {
			return invalid()
		}
		key = strings.ToUpper(key)
		tags[key] = append(tags[key], value)
	}
	if reader.Len() != 0 {
		return invalid()
	}
	return nil
}
func first(tags map[string][]string, key string) string {
	if values := tags[key]; len(values) > 0 {
		return values[0]
	}
	return ""
}
func adoptTags(d *metadata.Document, tags map[string][]string) error {
	d.Title = first(tags, "TITLE")
	d.Album = first(tags, "ALBUM")
	if len(d.Title) > 4096 || len(d.Album) > 4096 {
		return invalid()
	}
	for _, value := range tags["ARTIST"] {
		if value != "" {
			if len(value) > 512 || len(d.Artists) >= 64 {
				return invalid()
			}
			d.Artists = append(d.Artists, value)
		}
	}
	for _, binding := range []struct{ tag, role string }{{"ARTIST", "performer"}, {"ALBUMARTIST", "album_artist"}, {"COMPOSER", "composer"}, {"LYRICIST", "lyricist"}, {"CONDUCTOR", "conductor"}} {
		for _, name := range tags[binding.tag] {
			if name != "" {
				if len(name) > 512 || len(d.Credits) >= 64 {
					return invalid()
				}
				d.Credits = append(d.Credits, metadata.Credit{Name: name, Role: binding.role})
			}
		}
	}
	type point struct {
		index   int
		chapter metadata.Chapter
	}
	points := []point{}
	for key, values := range tags {
		if !strings.HasPrefix(key, "CHAPTER") {
			continue
		}
		suffix := strings.TrimPrefix(key, "CHAPTER")
		if strings.HasSuffix(suffix, "NAME") {
			continue
		}
		index, e := strconv.Atoi(suffix)
		if e != nil || index < 0 || len(suffix) > 4 {
			continue
		}
		if len(values) != 1 || len(points) >= metadata.MaxChapters {
			return invalid()
		}
		seconds, e := timestamp(values[0])
		if e != nil {
			return invalid()
		}
		name := first(tags, key+"NAME")
		if len(name) > 256 {
			return invalid()
		}
		points = append(points, point{index, metadata.Chapter{Title: name, Start: seconds}})
	}
	sort.Slice(points, func(i, j int) bool { return points[i].index < points[j].index })
	for i, p := range points {
		if i > 0 && (p.index == points[i-1].index || p.chapter.Start <= points[i-1].chapter.Start) {
			return invalid()
		}
		if d.DurationSeconds != nil && p.chapter.Start >= *d.DurationSeconds {
			return invalid()
		}
		if i+1 < len(points) {
			end := points[i+1].chapter.Start
			p.chapter.End = &end
		} else if d.DurationSeconds != nil {
			end := *d.DurationSeconds
			p.chapter.End = &end
		}
		d.Chapters = append(d.Chapters, p.chapter)
	}
	return nil
}
func timestamp(value string) (float64, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("timestamp")
	}
	hours, e := strconv.ParseUint(parts[0], 10, 32)
	if e != nil {
		return 0, e
	}
	minutes, e := strconv.ParseUint(parts[1], 10, 8)
	if e != nil || minutes > 59 {
		return 0, fmt.Errorf("timestamp")
	}
	seconds, e := strconv.ParseFloat(parts[2], 64)
	if e != nil || math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 || seconds >= 60 {
		return 0, fmt.Errorf("timestamp")
	}
	return float64(hours)*3600 + float64(minutes)*60 + seconds, nil
}
