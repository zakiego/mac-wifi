package collect

import (
	"context"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Volume is one mounted disk, with sizes in bytes.
type Volume struct {
	Name   string
	Mount  string
	Device string
	Total  uint64
	Free   uint64 // available to the user
}

// Used is what's taken, as Finder counts it: total minus available. On
// APFS this includes the other volumes sharing the container.
func (v Volume) Used() uint64 {
	if v.Free > v.Total {
		return 0
	}
	return v.Total - v.Free
}

// UsedFraction is Used over Total, 0 to 1.
func (v Volume) UsedFraction() float64 {
	if v.Total == 0 {
		return 0
	}
	return float64(v.Used()) / float64(v.Total)
}

// df -kP: "Filesystem 1024-blocks Used Available Capacity Mounted on".
// The filesystem and the mount point may contain spaces.
var dfRe = regexp.MustCompile(`^(.+?)\s+(\d+)\s+(\d+)\s+(\d+)\s+(\d+)%\s+(/.*)$`)

var containerRe = regexp.MustCompile(`^/dev/(disk\d+)`)

// ParseDF reads `df -kP` and returns the volumes worth showing: local
// disks only, without macOS's hidden system volumes, and one entry per APFS
// container, since its volumes share the same free space.
func ParseDF(out string) []Volume {
	type pick struct {
		v    Volume
		rank int
	}
	var order []string
	best := map[string]pick{}
	for line := range strings.Lines(out) {
		m := dfRe.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		if m == nil {
			continue
		}
		dev, mount := strings.TrimSpace(m[1]), strings.TrimSpace(m[6])
		cm := containerRe.FindStringSubmatch(dev)
		if cm == nil {
			continue // devfs, autofs maps, network shares, FUSE mounts
		}
		if strings.HasPrefix(mount, "/System/Volumes/") && mount != "/System/Volumes/Data" {
			continue
		}
		total, _ := strconv.ParseUint(m[2], 10, 64)
		avail, _ := strconv.ParseUint(m[4], 10, 64)
		if total == 0 {
			continue
		}
		rank := 2
		switch mount {
		case "/System/Volumes/Data":
			rank = 0
		case "/":
			rank = 1
		}
		if mount == "/Volumes/Recovery" {
			rank = 3
		}
		v := Volume{
			Name:   volumeName(mount),
			Mount:  mount,
			Device: dev,
			Total:  total * 1024,
			Free:   avail * 1024,
		}
		key := cm[1]
		cur, seen := best[key]
		if !seen {
			order = append(order, key)
		}
		if !seen || rank < cur.rank {
			best[key] = pick{v, rank}
		}
	}
	vols := make([]Volume, 0, len(order))
	for _, k := range order {
		vols = append(vols, best[k].v)
	}
	return vols
}

func volumeName(mount string) string {
	switch {
	case mount == "/" || mount == "/System/Volumes/Data":
		return "Startup disk"
	case strings.HasPrefix(mount, "/Volumes/"):
		return path.Base(mount)
	default:
		return mount
	}
}

// ReadVolumes runs `df -kP` and parses it.
func ReadVolumes(ctx context.Context, run Runner) ([]Volume, error) {
	if run == nil {
		run = ExecRunner
	}
	out, err := run(ctx, "df", "-kP")
	if len(out) == 0 && err != nil {
		return nil, err
	}
	// df exits non-zero when one mount can't be read but still prints the
	// rest, so keep what it printed.
	return ParseDF(string(out)), nil
}
