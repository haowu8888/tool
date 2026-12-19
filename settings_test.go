package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

// dataDir makes the app's data folder an empty one for the test and
// returns it.
func dataDir(t *testing.T) string {
	dir := t.TempDir()
	t.Setenv("AppData", dir)         // Windows
	t.Setenv("XDG_CONFIG_HOME", dir) // elsewhere
	dir = filepath.Join(dir, "Toolbox")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A damaged data file gives way to its backup, which a write then leaves
// be rather than replace with the damaged file.
func TestReadJSONFallsBackOnBackup(t *testing.T) {
	dir := dataDir(t)
	file := filepath.Join(dir, "notes.json")
	type data struct{ Text string }

	var d data
	if err := readJSON("notes.json", &d); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("without a file: %v, want os.ErrNotExist", err)
	}
	if err := writeJSON("notes.json", data{"first"}); err != nil {
		t.Fatal(err)
	}
	// The second write keeps the first as the backup.
	if err := writeJSON("notes.json", data{"second"}); err != nil {
		t.Fatal(err)
	}
	if err := readJSON("notes.json", &d); err != nil || d.Text != "second" {
		t.Fatalf("read %q, %v, want second", d.Text, err)
	}

	write(t, file, `{"Text":"sec`) // cut short
	d = data{}
	if err := readJSON("notes.json", &d); err != nil || d.Text != "first" {
		t.Fatalf("from a damaged file: %q, %v, want the backup's first", d.Text, err)
	}
	if b, _ := os.ReadFile(file + ".broken"); string(b) != `{"Text":"sec` {
		t.Errorf("the damaged file was kept as %q", b)
	}
	// An old backup is due for replacing, but not by a damaged file.
	old := time.Now().Add(-48 * time.Hour)
	os.Chtimes(file+".bak", old, old)
	if err := writeJSON("notes.json", data{"third"}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(file + ".bak"); !strings.Contains(string(b), "first") {
		t.Errorf("the backup became %s", b)
	}

	// Damaged without a backup: an error, and the file is left alone.
	os.Remove(file + ".bak")
	write(t, file, "")
	if err := readJSON("notes.json", &d); err == nil {
		t.Error("a damaged file without a backup read without an error")
	}
}

// The settings start as a copy of the defaults, which shares their slices:
// reading the file's overlay items must not write them over the defaults'.
func TestLoadKeepsDefaults(t *testing.T) {
	dir := dataDir(t)
	write(t, filepath.Join(dir, "settings.json"), `{"monitor":{"overlay":{"items":["net","mem"]}}}`)
	defaults := slices.Clone(defaultSettings.Monitor.Overlay.Items)

	st := &Settings{}
	if got := st.current().Monitor.Overlay.Items; !slices.Equal(got, []string{"net", "mem"}) {
		t.Errorf("items = %v, want the file's", got)
	}
	if got := defaultSettings.Monitor.Overlay.Items; !slices.Equal(got, defaults) {
		t.Errorf("the defaults became %v, want %v", got, defaults)
	}
}

// Appearance values out of range fall back, and a background picture can
// only name a file of the appearance folder.
func TestNormalizeAppearance(t *testing.T) {
	a := AppearanceSettings{Style: "neon", Accent: "red", Background: `..\..\secret.png`, Opacity: 5, Dim: 120, Blur: -3, Cards: 10}
	normalizeAppearance(&a)
	want := AppearanceSettings{Style: "default", Accent: "#3b82f6", Background: "", Opacity: 10, Dim: 90, Blur: 0, Cards: 40}
	if a != want {
		t.Errorf("got %+v, want %+v", a, want)
	}
	a = AppearanceSettings{Style: "mint", Accent: "#8B5CF6", Background: "bg-1.jpg", Dim: 0, Blur: 12, Cards: 0}
	normalizeAppearance(&a)
	want = AppearanceSettings{Style: "mint", Accent: "#8b5cf6", Background: "bg-1.jpg", Opacity: 100, Dim: 0, Blur: 12, Cards: 85}
	if a != want {
		t.Errorf("got %+v, want %+v", a, want)
	}
}

func TestNormalizePetImages(t *testing.T) {
	w := WidgetSettings{Pet: "custom", Image: "pet-2.png", Images: []string{"pet-1.png", "../x.png", "pet-1.png"}}
	normalizePetImages(&w)
	if !reflect.DeepEqual(w.Images, []string{"pet-1.png", "pet-2.png"}) || w.Image != "pet-2.png" {
		t.Fatalf("an older image joins the list, the unsafe and twice named go: %+v", w)
	}
	w.Image = ""
	normalizePetImages(&w)
	if w.Image != "pet-1.png" || w.Pet != "custom" {
		t.Fatalf("custom without an image shows the first: %+v", w)
	}
	w = WidgetSettings{Pet: "custom"}
	normalizePetImages(&w)
	if w.Pet != "ball" || w.Images == nil {
		t.Fatalf("custom without pictures is the ball: %+v", w)
	}
}

func TestFloatingPlaceAdaptsAcrossDisplays(t *testing.T) {
	// Virtual display: 1920x1080 @ 100% (work height 1032), widget stuck to right edge.
	virt := mygo.Rectangle{X: 0, Y: 0, Width: 1920, Height: 1032}
	// Physical display: 2520x1680 @ 150% -> 1680x1120 DIPs (work height 1072).
	phys := mygo.Rectangle{X: 0, Y: 0, Width: 1680, Height: 1072}

	p := makeFloatingPlaceOn(virt, 1920-86, 658, 86, 86, 1)
	x, y, ok := p.resolveOn(phys, 52, 52)
	if !ok || x != 1680-52 {
		t.Fatalf("right-edge widget on physical display: got (%d, %d) ok=%v, want x=%d", x, y, ok, 1680-52)
	}
	if y < 670 || y > 710 {
		t.Fatalf("proportional y on physical display: got %d, want ~690", y)
	}
	// Switching back to the virtual display restores the exact original coordinates.
	bx, by, ok := p.resolveOn(virt, 86, 86)
	if !ok || bx != 1920-86 || by != 658 {
		t.Fatalf("back on virtual display: got (%d, %d) ok=%v, want (%d, 658)", bx, by, ok, 1920-86)
	}

	// Non-edge overlay scales proportionally in both axes.
	op := makeFloatingPlaceOn(phys, 840-210, 16, 420, 34, 0)
	ox, oy, ok := op.resolveOn(virt, 420, 34)
	if !ok || ox < 940-210 || ox > 980-210 || oy < 10 || oy > 22 {
		t.Fatalf("centered overlay on virtual display: got (%d, %d) ok=%v", ox, oy, ok)
	}
}

func TestWindowSizePresetAndNormalize(t *testing.T) {
	if w, h := windowPresetSize("compact"); w != 760 || h != 540 {
		t.Fatalf("compact = %dx%d, want 760x540", w, h)
	}
	if w, h := windowPresetSize("medium"); w != 920 || h != 620 {
		t.Fatalf("medium = %dx%d, want 920x620", w, h)
	}
	if w, h := windowPresetSize("wide"); w != 1160 || h != 740 {
		t.Fatalf("wide = %dx%d, want 1160x740", w, h)
	}
	if w, h := windowPresetSize("unknown"); w != 760 || h != 540 {
		t.Fatalf("unknown fallback = %dx%d, want 760x540", w, h)
	}
	s := defaultSettings
	s.WindowSize = "giant"
	normalize(&s)
	if s.WindowSize != "compact" {
		t.Fatalf("normalize invalid WindowSize = %q, want compact", s.WindowSize)
	}
}
