// SPDX-License-Identifier: MIT
// Provenance: original

package dejavu

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// embeddedTTF decompresses an embedded font for the tests.
func embeddedTTF(t *testing.T, name string) []byte {
	t.Helper()
	gz, err := fontFiles.ReadFile("fonts/" + name + ".ttf.gz")
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestParseCollectionMember checks that parse reads a font whose directory
// sits at a nonzero offset, as in a TrueType collection.
func TestParseCollectionMember(t *testing.T) {
	ttf := embeddedTTF(t, "DejaVuSans")
	const base = 16
	ttc := make([]byte, base+len(ttf))
	copy(ttc, "ttcf")
	binary.BigEndian.PutUint32(ttc[4:], 0x00010000)
	binary.BigEndian.PutUint32(ttc[8:], 1)
	binary.BigEndian.PutUint32(ttc[12:], base)
	copy(ttc[base:], ttf)
	// Collection table offsets are absolute, from the start of the file.
	n := int(binary.BigEndian.Uint16(ttc[base+4:]))
	for i := range n {
		rec := base + 12 + 16*i
		binary.BigEndian.PutUint32(ttc[rec+8:], binary.BigEndian.Uint32(ttc[rec+8:])+base)
	}
	f, err := parse("member", ttc, base)
	if err != nil {
		t.Fatal(err)
	}
	if f.GlyphIndex('A') == 0 {
		t.Error("member has no glyph for A")
	}
	if _, err := parse("member", ttc, base+1); err == nil {
		t.Error("a misaligned member directory parsed without an error")
	}
}

// TestLoadHostFaceEnv checks the HostFontEnv override: an unreadable file
// gives no host face, and a font without CJK glyphs is not usable.
func TestLoadHostFaceEnv(t *testing.T) {
	if f := loadHostFace(func(string) string { return "/no/such/font.ttf" }); f != nil {
		t.Errorf("unreadable file: got %v, want nil", f.Name())
	}
	// DejaVu Sans has no CJK glyph, so it is not usable as the fallback.
	path := filepath.Join(t.TempDir(), "dejavu.ttf")
	if err := os.WriteFile(path, embeddedTTF(t, "DejaVuSans"), 0o600); err != nil {
		t.Fatal(err)
	}
	if f := loadHostFace(func(string) string { return path }); f != nil {
		t.Errorf("font without the probe glyph: got %v, want nil", f.Name())
	}
}

// TestLoadHostFacePlatform checks the platform defaults when a known CJK
// font exists on the host.
func TestLoadHostFacePlatform(t *testing.T) {
	paths := hostFontPaths[runtime.GOOS]
	found := false
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			found = true
		}
	}
	if !found {
		t.Skip("no known host font on this machine")
	}
	f := loadHostFace(func(string) string { return "" })
	if f == nil {
		t.Fatal("no host face found")
	}
	if !f.HasGlyph(hostProbe) {
		t.Errorf("host face %v has no glyph for the probe", f.Name())
	}
	if len(f.Outline(f.GlyphIndex(hostProbe), 14)) == 0 {
		t.Errorf("host face %v gives no outline for the probe", f.Name())
	}
}
