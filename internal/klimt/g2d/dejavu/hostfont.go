// SPDX-License-Identifier: MIT
// Provenance: original

package dejavu

import (
	"encoding/binary"
	"os"
	"runtime"
	"sync"

	"github.com/ekalinin/gopuml/internal/klimt/font"
)

// The embedded DejaVu fonts cover no CJK script. Java's logical fonts fall
// back to the host fonts for the code points they lack; this file does the
// same for the raster (PNG) driver: the first usable host font with CJK
// glyphs — PingFang on macOS, WenQuanYi or Droid Sans Fallback on Linux,
// Microsoft YaHei on Windows — supplies the outlines of the characters the
// embedded fonts miss. Only TrueType (glyf) fonts work; CFF-based ones such
// as Noto Sans CJK are skipped. Text measurement does not use the host
// font: it comes from the metrics tables of internal/klimt/font, with East
// Asian Wide code points at a full em.

// HostFontEnv names the environment variable that points at the host font
// file (TTF or TTC) to use instead of the platform defaults.
const HostFontEnv = "GOPUML_HOST_FONT"

// hostFontPaths are the candidate host fonts by platform, most wanted
// first. Every entry is a TrueType font or collection with CJK coverage.
var hostFontPaths = map[string][]string{
	"darwin": {
		"/System/Library/Fonts/PingFang.ttc",
		"/System/Library/Fonts/STHeiti Medium.ttc",
		"/System/Library/Fonts/Supplemental/Arial Unicode.ttf",
	},
	"linux": {
		"/usr/share/fonts/truetype/wqy/wqy-microhei.ttc",
		"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
		"/usr/share/fonts/truetype/droid/DroidSansFallbackFull.ttf",
		"/usr/share/fonts/truetype/arphic/uming.ttc",
		"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
	},
	"windows": {
		`C:\Windows\Fonts\msyh.ttc`,
		`C:\Windows\Fonts\simhei.ttf`,
		`C:\Windows\Fonts\simsun.ttc`,
	},
}

// hostProbe is the character that tells whether a face is worth using as
// the CJK fallback: U+4E2D, the first common ideograph.
const hostProbe = '中'

// HostFace returns the host face for the glyphs the embedded fonts lack, or
// nil when no usable host font exists (an unknown platform, no font found,
// or a js/wasm build). The font file is read once, on first use.
func HostFace() *Face {
	return hostFaceOnce()
}

var hostFaceOnce = sync.OnceValue(func() *Face {
	return loadHostFace(os.Getenv)
})

// loadHostFace loads the host face: the file of HostFontEnv when it is set,
// else the platform defaults. An unreadable or unusable file gives nil.
func loadHostFace(getenv func(string) string) *Face {
	if path := getenv(HostFontEnv); path != "" {
		return loadHostFile(path)
	}
	for _, path := range hostFontPaths[runtime.GOOS] {
		if f := loadHostFile(path); f != nil {
			return f
		}
	}
	return nil
}

// loadHostFile parses the first usable font of a TTF or TTC file: one that
// has TrueType outlines and a glyph for the probe character.
func loadHostFile(path string) *Face {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	if len(data) >= 12 && string(data[:4]) == "ttcf" {
		n := int(binary.BigEndian.Uint32(data[8:]))
		for i := range n {
			at := 12 + 4*i
			if at+4 > len(data) {
				break
			}
			base := int(binary.BigEndian.Uint32(data[at:]))
			if f := usableHostFace(path, data, base); f != nil {
				return f
			}
		}
		return nil
	}
	return usableHostFace(path, data, 0)
}

// usableHostFace parses the font whose directory starts at base and returns
// it when it can substitute for the embedded fonts.
func usableHostFace(name string, data []byte, base int) *Face {
	f, err := parse(name, data, base)
	if err != nil || !f.HasGlyph(hostProbe) {
		return nil
	}
	f.family, f.style = Sans, font.AwtPlain
	return f
}
