package main

import (
	"context"
	"log"
	"os"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mac-wifi-disk/internal/collect"
)

const (
	wifiEvery = 5 * time.Second
	pingEvery = 3 // ping on every third Wi-Fi refresh (15 s)
)

// debug logs each refresh to stderr when MAC_WIFI_DISK_DEBUG is set, to
// check a built app from the terminal.
var debug = os.Getenv("MAC_WIFI_DISK_DEBUG") != ""

func main() {
	col := collect.NewCollector(nil)

	var win *mygo.Window
	a := newApp(func(fn func()) { win.Update(fn) })

	mygo.App.WhenReady(func() {
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "Wi-Fi",
			Width:     520,
			Height:    760,
			MinWidth:  400,
			MinHeight: 420,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		go wifiLoop(context.Background(), a, col)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// wifiLoop refreshes Wi-Fi every few seconds and pings now and then. Runs
// in its own goroutine and touches a only inside a.post, on the main thread.
func wifiLoop(ctx context.Context, a *app, col *collect.Collector) {
	post := a.post
	for i := 0; ; i++ {
		rctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		w, err := col.ReadWiFi(rctx)
		cancel()
		at := time.Now()
		if debug {
			log.Printf("wifi: %+v err=%v", w, err)
		}

		var pings []pingResult
		if err == nil && w.Connected && i%pingEvery == 0 {
			pings = pingAll(ctx, col, w.Router)
		}
		post(func() {
			a.setWiFi(w, err, at)
			if pings != nil {
				a.wifi.pings = pings
			}
			if a.onChange != nil {
				a.onChange()
			}
		})

		select {
		case <-ctx.Done():
			return
		case <-time.After(wifiEvery):
		}
	}
}

func pingAll(ctx context.Context, col *collect.Collector, router string) []pingResult {
	targets := []pingResult{{Name: "Router", Host: router}, {Name: "1.1.1.1", Host: "1.1.1.1"}}
	if router == "" {
		targets = targets[1:]
	}
	var wg sync.WaitGroup
	for i := range targets {
		wg.Go(func() {
			pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			targets[i].RTT, targets[i].Err = col.Ping(pctx, targets[i].Host)
		})
	}
	wg.Wait()
	if debug {
		log.Printf("pings: %+v", targets)
	}
	return targets
}
