// SPDX-FileCopyrightText: 2026 dot-1245
// SPDX-License-Identifier: AGPL-3.0-or-later

package flac

import (
	"bytes"
	"encoding/binary"
	"github.com/dfmpd/dfmpd-sdk/media"
	"testing"
)

func fixture(tags []string) []byte {
	var b bytes.Buffer
	b.WriteString("fLaC")
	b.Write([]byte{0, 0, 0, 34})
	stream := make([]byte, 34)
	binary.BigEndian.PutUint64(stream[10:18], uint64(48000)<<44|uint64(48000*120))
	b.Write(stream)
	var comments bytes.Buffer
	binary.Write(&comments, binary.LittleEndian, uint32(0))
	binary.Write(&comments, binary.LittleEndian, uint32(len(tags)))
	for _, tag := range tags {
		binary.Write(&comments, binary.LittleEndian, uint32(len(tag)))
		comments.WriteString(tag)
	}
	n := comments.Len()
	b.Write([]byte{128 | 4, byte(n >> 16), byte(n >> 8), byte(n)})
	b.Write(comments.Bytes())
	return b.Bytes()
}

var subject = media.Reference{InstanceID: "account", Kind: "track", ID: "opaque"}

func TestOriginalChaptersAndCredits(t *testing.T) {
	data := fixture([]string{"TITLE=fixture", "ARTIST=one", "ARTIST=two", "COMPOSER=writer", "CHAPTER001=00:00:00.000", "CHAPTER001NAME=intro", "CHAPTER002=00:01:00.250", "CHAPTER002NAME=next"})
	doc, e := Parse(bytes.NewReader(data), subject)
	if e != nil {
		t.Fatal(e)
	}
	if doc.Subject != subject || len(doc.Chapters) != 2 || doc.Chapters[1].Start != 60.25 || *doc.Chapters[0].End != 60.25 || *doc.Chapters[1].End != 120 || len(doc.Artists) != 2 || len(doc.Credits) != 3 {
		t.Fatal("metadata details lost")
	}
	if !bytes.Equal(data, fixture([]string{"TITLE=fixture", "ARTIST=one", "ARTIST=two", "COMPOSER=writer", "CHAPTER001=00:00:00.000", "CHAPTER001NAME=intro", "CHAPTER002=00:01:00.250", "CHAPTER002NAME=next"})) {
		t.Fatal("input mutated")
	}
}
func TestBadAndMissingChapters(t *testing.T) {
	for _, tags := range [][]string{{"CHAPTER001=bad"}, {"CHAPTER001=00:00:01", "CHAPTER002=00:00:00"}, {"CHAPTER001=00:02:00"}, {"CHAPTER001=00:00:NaN"}, {"CHAPTER001=00:00:01", "CHAPTER001=00:00:02"}} {
		if _, e := Parse(bytes.NewReader(fixture(tags)), subject); e == nil {
			t.Fatal("invalid chapter set accepted")
		}
	}
	doc, e := Parse(bytes.NewReader(fixture(nil)), subject)
	if e != nil || len(doc.Chapters) != 0 {
		t.Fatal("empty is not supported-empty", e)
	}
	data := fixture(nil)
	for _, n := range []int{0, 3, 7, len(data) - 1} {
		if _, e := Parse(bytes.NewReader(data[:n]), subject); e == nil {
			t.Fatal("truncated accepted")
		}
	}
	if _, e := Parse(bytes.NewReader([]byte("RIFFinvalid")), subject); e == nil {
		t.Fatal("unsupported format accepted")
	}
}
