package collect

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// DirSize is a folder and the disk space its files take.
type DirSize struct {
	Path  string // absolute
	Bytes uint64
	Files int
}

// ScanProgress reports how far a scan has come.
type ScanProgress struct {
	Done    int    // top-level entries finished
	Total   int    // top-level entries to scan
	Current string // the top-level entry being scanned
	Bytes   uint64 // bytes counted so far
	Files   int    // files counted so far
}

// Fraction is Done over Total, 0 to 1.
func (p ScanProgress) Fraction() float64 {
	if p.Total == 0 {
		return 0
	}
	return float64(p.Done) / float64(p.Total)
}

// ScanOptions configures Scan.
type ScanOptions struct {
	Root     string
	MaxDepth int // folders this deep under Root are ranked; 1 is Root's children
	Top      int // how many to return
	// Progress, if set, is called from the scanning goroutine, at most
	// about every ProgressEvery and once per finished top-level entry.
	Progress      func(ScanProgress)
	ProgressEvery time.Duration
}

// Scan walks Root and returns the largest folders up to MaxDepth levels
// below it, biggest first. Nested folders are ranked alongside their
// parents, so ~/Library and ~/Library/Caches can both appear.
//
// It only reads metadata: it never follows symlinks, never crosses into
// other mounted volumes, skips what it can't read, and never changes or
// deletes anything. It stops early with ctx.Err() when ctx is cancelled.
func Scan(ctx context.Context, opt ScanOptions) ([]DirSize, error) {
	if opt.MaxDepth < 1 {
		opt.MaxDepth = 1
	}
	if opt.Top < 1 {
		opt.Top = 20
	}
	if opt.ProgressEvery <= 0 {
		opt.ProgressEvery = 100 * time.Millisecond
	}
	root := filepath.Clean(opt.Root)
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	rootDev, haveDev := deviceOf(root)

	sizes := map[string]*DirSize{}
	var prog ScanProgress
	prog.Total = len(entries)
	last := time.Time{}
	report := func(force bool) {
		if opt.Progress == nil {
			return
		}
		if now := time.Now(); force || now.Sub(last) >= opt.ProgressEvery {
			last = now
			opt.Progress(prog)
		}
	}

	for _, top := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		prog.Current = top.Name()
		report(true)
		topPath := filepath.Join(root, top.Name())
		if top.Type()&fs.ModeSymlink != 0 {
			prog.Done++
			continue
		}
		walkErr := filepath.WalkDir(topPath, func(p string, d fs.DirEntry, err error) error {
			if cerr := ctx.Err(); cerr != nil {
				return cerr
			}
			if err != nil {
				if d != nil && d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if d.Type()&fs.ModeSymlink != 0 {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if haveDev {
					if dev, ok := statDevice(info); ok && dev != rootDev {
						return fs.SkipDir // another volume mounted inside home
					}
				}
				return nil
			}
			n := diskBytes(info)
			prog.Bytes += n
			prog.Files++
			addToAncestors(sizes, root, p, opt.MaxDepth, n)
			report(false)
			return nil
		})
		if walkErr != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		prog.Done++
	}
	prog.Current = ""
	report(true)

	out := make([]DirSize, 0, len(sizes))
	for _, s := range sizes {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].Path < out[j].Path
	})
	if len(out) > opt.Top {
		out = out[:opt.Top]
	}
	return out, nil
}

// addToAncestors adds n bytes to every folder between root and file, up to
// maxDepth levels below root.
func addToAncestors(sizes map[string]*DirSize, root, file string, maxDepth int, n uint64) {
	rel, err := filepath.Rel(root, filepath.Dir(file))
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return // a file directly in root belongs to no ranked folder
	}
	parts := strings.Split(rel, string(filepath.Separator))
	dir := root
	for i := 0; i < len(parts) && i < maxDepth; i++ {
		dir = filepath.Join(dir, parts[i])
		s := sizes[dir]
		if s == nil {
			s = &DirSize{Path: dir}
			sizes[dir] = s
		}
		s.Bytes += n
		s.Files++
	}
}

// diskBytes is the space a file takes on disk, from its allocated blocks,
// so sparse files (VM disk images) count what they really use.
func diskBytes(info fs.FileInfo) uint64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Blocks >= 0 {
		return uint64(st.Blocks) * 512
	}
	if info.Size() < 0 {
		return 0
	}
	return uint64(info.Size())
}

func deviceOf(path string) (uint64, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, false
	}
	return statDevice(info)
}

func statDevice(info fs.FileInfo) (uint64, bool) {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Dev), true
	}
	return 0, false
}
