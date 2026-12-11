// SPDX-License-Identifier: MIT
// Provenance: original

package font

// wideRanges are the code point ranges that are East Asian Wide or
// Fullwidth: CJK ideographs, kana, Hangul, compatibility ideographs,
// fullwidth forms and CJK punctuation. On a JVM with CJK fonts the logical
// fonts fall back to a CJK font where these code points advance a full em;
// the embedded metrics tables were dumped without such fonts, so they lack
// these ranges.
var wideRanges = [][2]rune{
	{0x1100, 0x115F},   // Hangul Jamo
	{0x2E80, 0x303E},   // CJK Radicals .. CJK Symbols and Punctuation
	{0x3041, 0x33FF},   // Hiragana .. CJK Compatibility
	{0x3400, 0x4DBF},   // CJK Unified Ideographs Extension A
	{0x4E00, 0x9FFF},   // CJK Unified Ideographs
	{0xA000, 0xA4CF},   // Yi
	{0xAC00, 0xD7A3},   // Hangul Syllables
	{0xF900, 0xFAFF},   // CJK Compatibility Ideographs
	{0xFE30, 0xFE6F},   // CJK Compatibility Forms, Small Form Variants
	{0xFF00, 0xFF60},   // Fullwidth Forms
	{0xFFE0, 0xFFE6},   // Fullwidth Signs
	{0x20000, 0x2FFFD}, // CJK Extension B and beyond
	{0x30000, 0x3FFFD}, // CJK Extension G and beyond
}

// isEastAsianWide reports whether cp is East Asian Wide or Fullwidth and so
// occupies a full em in a CJK font.
func isEastAsianWide(cp rune) bool {
	for _, r := range wideRanges {
		if cp < r[0] {
			return false
		}
		if cp <= r[1] {
			return true
		}
	}
	return false
}
