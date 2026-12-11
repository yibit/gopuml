// SPDX-License-Identifier: MIT
// Provenance: original

package klimt

import (
	"os"
	"strings"
	"testing"
)

// TestRegenerateCreoleGolden rewrites testdata/golden/creole.golden with the
// current creole dump. It runs only with REGENERATE_GOLDEN=1 and exists to
// update the golden after an intended change of the font metrics, such as
// the full-em advance of East Asian Wide code points.
func TestRegenerateCreoleGolden(t *testing.T) {
	if os.Getenv("REGENERATE_GOLDEN") != "1" {
		t.Skip("set REGENERATE_GOLDEN=1 to regenerate")
	}
	lines := creoleGoldenLines(t)
	if err := os.WriteFile("testdata/golden/creole.golden", []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
