package collect

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestParseDF(t *testing.T) {
	vols := ParseDF(string(sample(t, "df.txt")))
	want := []Volume{
		{Name: "Startup disk", Mount: "/System/Volumes/Data", Device: "/dev/disk3s5", Total: 239362496 * 1024, Free: 8327748 * 1024},
		{Name: "Backup Drive", Mount: "/Volumes/Backup Drive", Device: "/dev/disk5s1", Total: 976490576 * 1024, Free: 564490576 * 1024},
	}
	if len(vols) != len(want) {
		t.Fatalf("got %d volumes: %+v", len(vols), vols)
	}
	for i := range want {
		if vols[i] != want[i] {
			t.Errorf("volume %d:\n got  %+v\n want %+v", i, vols[i], want[i])
		}
	}
	data := vols[0]
	if data.Used() != (239362496-8327748)*1024 {
		t.Errorf("used %d", data.Used())
	}
	if f := data.UsedFraction(); f < 0.96 || f > 0.97 {
		t.Errorf("fraction %v", f)
	}
}

func TestParseDFRootOnly(t *testing.T) {
	vols := ParseDF("Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/disk1s1 1000 400 600 40% /\n")
	if len(vols) != 1 || vols[0].Mount != "/" || vols[0].Name != "Startup disk" || vols[0].Used() != 400*1024 {
		t.Errorf("got %+v", vols)
	}
}

func TestReadVolumesKeepsPartialOutput(t *testing.T) {
	run := func(context.Context, string, ...string) ([]byte, error) {
		return sample(t, "df.txt"), errors.New("exit status 1")
	}
	vols, err := ReadVolumes(context.Background(), run)
	if err != nil || len(vols) != 2 {
		t.Errorf("got %d volumes, %v", len(vols), err)
	}
}

func writeFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, size)
	for i := range b {
		b[i] = 1 // not sparse
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScan(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Library", "Caches", "a.bin"), 300_000)
	writeFile(t, filepath.Join(root, "Library", "Caches", "deep", "b.bin"), 200_000)
	writeFile(t, filepath.Join(root, "Library", "Prefs", "p.plist"), 10_000)
	writeFile(t, filepath.Join(root, "Movies", "m.mov"), 400_000)
	writeFile(t, filepath.Join(root, "loose.txt"), 900_000) // in root itself, not ranked
	if err := os.Symlink(filepath.Join(root, "Movies"), filepath.Join(root, "MoviesLink")); err != nil {
		t.Fatal(err)
	}

	var progress []ScanProgress
	got, err := Scan(context.Background(), ScanOptions{
		Root: root, MaxDepth: 2, Top: 3,
		Progress: func(p ScanProgress) { progress = append(progress, p) },
	})
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{}
	for _, d := range got {
		paths = append(paths, d.Path)
	}
	want := []string{
		filepath.Join(root, "Library"),
		filepath.Join(root, "Library", "Caches"),
		filepath.Join(root, "Movies"),
	}
	if len(paths) != len(want) {
		t.Fatalf("got %q", paths)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Errorf("rank %d: got %q, want %q", i, paths[i], want[i])
		}
	}
	if got[0].Bytes < 510_000 || got[0].Files != 3 || got[1].Files != 2 {
		t.Errorf("Library %+v, Caches %+v", got[0], got[1])
	}
	last := progress[len(progress)-1]
	if last.Done != last.Total || last.Total != 4 || last.Files != 5 {
		t.Errorf("last progress %+v", last)
	}
}

func TestScanCancelled(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "x"), 10)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Scan(ctx, ScanOptions{Root: root}); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
}

func TestScanNeverWrites(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "x"), 1000)
	before, _ := os.Stat(filepath.Join(root, "a", "x"))
	if _, err := Scan(context.Background(), ScanOptions{Root: root}); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(filepath.Join(root, "a", "x"))
	if err != nil || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		t.Errorf("file changed: %v", err)
	}
}
