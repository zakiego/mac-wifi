package main

import (
	"bytes"
	"testing"
)

func TestMenuBarTitle(t *testing.T) {
	for rssi, want := range map[int]string{-73: " -73 dBm", -100: "-100 dBm", -9: "  -9 dBm"} {
		if got := trayTitle(rssi); got != want {
			t.Errorf("trayTitle(%d) = %q, want %q", rssi, got, want)
		}
	}
	if len(barsIcon(0)) == 0 || bytes.Equal(barsIcon(0), barsIcon(4)) {
		t.Error("bar icons missing or identical")
	}
}
