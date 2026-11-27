package main

import (
	"fmt"
	"time"

	"mac-wifi-disk/internal/collect"
)

// app is the state the window shows. The view reads it on the main thread;
// background work changes it only through post.
type app struct {
	wifi wifiState

	// post runs fn on the main thread and redraws: Window.Update in the
	// app, a queue the test drains in tests.
	post func(fn func())
	// onChange, if set, runs on the main thread after each refresh.
	onChange func()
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

func newApp(post func(func())) *app {
	return &app{post: post}
}

// setWiFi stores a new Wi-Fi snapshot. Runs on the main thread.
func (a *app) setWiFi(w collect.WiFi, err error, at time.Time) {
	a.wifi.loaded = true
	a.wifi.info, a.wifi.err, a.wifi.updated = w, err, at
	if err != nil || !w.Connected {
		a.wifi.pings = nil
	}
}

func formatMillis(d time.Duration) string {
	ms := float64(d) / float64(time.Millisecond)
	if ms < 10 {
		return fmt.Sprintf("%.1f ms", ms)
	}
	return fmt.Sprintf("%.0f ms", ms)
}
