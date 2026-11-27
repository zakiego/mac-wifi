package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"mac-wifi-disk/internal/collect"
)

// app is the state the window shows. The view reads it on the main thread;
// background work changes it only through post.
type app struct {
	tab  int
	home string

	wifi wifiState
	disk diskState

	// post runs fn on the main thread and redraws: Window.Update in the
	// app, a queue the test drains in tests.
	post func(fn func())
	// scanFn finds the biggest folders. It calls progress from its own
	// goroutine.
	scanFn func(ctx context.Context, progress func(collect.ScanProgress)) ([]collect.DirSize, error)
}

type wifiState struct {
	loaded  bool
	info    collect.WiFi
	err     error
	updated time.Time
	pings   []pingResult
}

type pingResult struct {
	Name string
	Host string
	RTT  time.Duration
	Err  error
}

type diskState struct {
	loaded  bool
	volumes []collect.Volume
	err     error
	scan    scanState
}

type scanState struct {
	running   bool
	finished  bool
	cancelled bool
	gen       int
	cancel    context.CancelFunc
	progress  collect.ScanProgress
	results   []collect.DirSize
	err       error
	started   time.Time
	took      time.Duration
}

func newApp(home string, post func(func())) *app {
	a := &app{home: home, post: post}
	a.scanFn = func(ctx context.Context, progress func(collect.ScanProgress)) ([]collect.DirSize, error) {
		return collect.Scan(ctx, collect.ScanOptions{
			Root: home, MaxDepth: 2, Top: 20, Progress: progress,
			ProgressEvery: 150 * time.Millisecond,
		})
	}
	return a
}

// setWiFi stores a new Wi-Fi snapshot. Runs on the main thread.
func (a *app) setWiFi(w collect.WiFi, err error, at time.Time) {
	a.wifi.loaded = true
	a.wifi.info, a.wifi.err, a.wifi.updated = w, err, at
	if err != nil || !w.Connected {
		a.wifi.pings = nil
	}
}

// setVolumes stores the volume list. Runs on the main thread.
func (a *app) setVolumes(v []collect.Volume, err error) {
	a.disk.loaded = true
	a.disk.volumes, a.disk.err = v, err
}

// startScan runs a folder scan in a goroutine. A scan started while one
// runs cancels the old one, and results from it are dropped.
func (a *app) startScan() {
	if a.disk.scan.cancel != nil {
		a.disk.scan.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.disk.scan.gen++
	gen := a.disk.scan.gen
	a.disk.scan = scanState{running: true, gen: gen, cancel: cancel, started: time.Now()}

	scanFn, post := a.scanFn, a.post
	go func() {
		results, err := scanFn(ctx, func(p collect.ScanProgress) {
			post(func() {
				if a.disk.scan.gen == gen && a.disk.scan.running {
					a.disk.scan.progress = p
				}
			})
		})
		post(func() {
			if a.disk.scan.gen != gen {
				return
			}
			s := &a.disk.scan
			s.running, s.finished, s.cancel = false, true, nil
			s.took = time.Since(s.started)
			switch {
			case errors.Is(err, context.Canceled):
				s.cancelled = true
			case err != nil:
				s.err = err
			default:
				s.results = results
			}
		})
		cancel()
	}()
}

// cancelScan asks the running scan to stop. Its goroutine reports back.
func (a *app) cancelScan() {
	if a.disk.scan.cancel != nil {
		a.disk.scan.cancel()
	}
}

// shortPath shows paths under home with a tilde.
func (a *app) shortPath(p string) string {
	if a.home == "" {
		return p
	}
	if p == a.home {
		return "~"
	}
	if rel, err := filepath.Rel(a.home, p); err == nil && !strings.HasPrefix(rel, "..") {
		return "~/" + rel
	}
	return p
}

// formatBytes uses decimal units, as Finder does.
func formatBytes(n uint64) string {
	const unit = 1000
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for m := n / unit; m >= unit && exp < 4; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "kMGTP"[exp])
}

func formatMillis(d time.Duration) string {
	ms := float64(d) / float64(time.Millisecond)
	if ms < 10 {
		return fmt.Sprintf("%.1f ms", ms)
	}
	return fmt.Sprintf("%.0f ms", ms)
}

// formatCount puts thousands separators in n.
func formatCount(n int) string {
	s := fmt.Sprint(n)
	if n < 0 {
		return s
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}
