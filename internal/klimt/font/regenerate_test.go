// SPDX-License-Identifier: MIT
// Provenance: original

package font

import (
	"encoding/json"
	"os"
	"testing"
)

// TestRegenerateSamples rewrites metrics/testdata/samples.json with the
// widths the current metrics give, keeping the other fields. It runs only
// with REGENERATE_SAMPLES=1 and exists to update the samples after an
// intended change of the metrics, such as the full-em advance of East Asian
// Wide code points.
func TestRegenerateSamples(t *testing.T) {
	if os.Getenv("REGENERATE_SAMPLES") != "1" {
		t.Skip("set REGENERATE_SAMPLES=1 to regenerate")
	}
	samples := readSamples(t)
	bounders := []StringBounder{NewStringBounderSvg(nil), StringBounderAwt{}}
	for i, s := range samples {
		font := Build(s.Family, faceOfStyle(t, s.Style), s.Size)
		for _, b := range bounders {
			dim := b.CalculateDimension(font, s.Text)
			s.Width = dim.Width
			s.Height = dim.Height
			s.Descent = b.Descent(font, s.Text)
		}
		samples[i] = s
	}
	data, err := json.Marshal(map[string]any{"samples": samples})
	if err != nil {
		t.Fatal(err)
	}
	out := os.Getenv("REGENERATE_SAMPLES_OUT")
	if out == "" {
		t.Fatal("set REGENERATE_SAMPLES_OUT to the output file")
	}
	if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
