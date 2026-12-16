package jsgen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glycerine/greenpack/cfg"
)

// greenpack -js emits exactly what greenpack-js's generator emits (and
// greenpack-rs -js): test_vectors/*.js come from greenpack-js, whose
// tests regenerate them from the .go.txt schemas there and require the
// same bytes. The schemas are .go.txt so Go does not build them.
func TestSameAsGreenpackJS(t *testing.T) {
	for _, c := range []struct{ schema, label, want string }{
		{"gocompat_types.go.txt", "types.go", "gocompat_gen.js"},
		{"delegate3_schema.go.txt", "delegate3_schema.go", "deleg3_gen.js"},
	} {
		got, err := GenerateFiles(&cfg.GreenConfig{}, []string{filepath.Join("test_vectors", c.schema)}, c.label, DefaultImport)
		if err != nil {
			t.Fatalf("%s: %v", c.schema, err)
		}
		want, err := os.ReadFile(filepath.Join("test_vectors", c.want))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(want) {
			os.WriteFile(filepath.Join(t.TempDir(), c.want), got, 0600)
			t.Fatalf("%s: -js output differs from greenpack-js's %s:\n%s", c.schema, c.want, firstDiff(string(got), string(want)))
		}
	}
}

func TestJSString(t *testing.T) {
	if got, want := JSString("a\"b\\c\n\x01é"), `"a\"b\\c\n\u0001é"`; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func firstDiff(a, b string) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	lo := i - 200
	if lo < 0 {
		lo = 0
	}
	end := func(s string) string {
		if i+200 < len(s) {
			return s[lo : i+200]
		}
		return s[lo:]
	}
	return "--- got\n" + end(a) + "\n--- want\n" + end(b)
}
