// Package wifiname reads the name of the current Wi-Fi network in the
// app's own process, with CoreWLAN, after asking for Location Services
// access. macOS redacts the SSID and BSSID from processes without that
// access, and the command-line tools the collector runs never get it, so
// this is the only way the app sees the real name.
package wifiname

// Access is the app's Location Services authorization.
type Access string

const (
	AccessNotDetermined Access = "not_determined"
	AccessDenied        Access = "denied"
	AccessRestricted    Access = "restricted"
	AccessAuthorized    Access = "authorized"
)

// Network is what CoreWLAN reports for an interface. Fields are empty when
// macOS withholds them or the interface is not associated.
type Network struct {
	SSID  string
	BSSID string
}

// Reader asks for Location access and reads the network name.
//
//mygo:native
//mygo:mainthread
type Reader interface {
	// RequestAccess shows the Location Services prompt when the user has
	// not answered it yet, and does nothing otherwise.
	RequestAccess()
	// Access returns the current authorization.
	Access() Access
	// Network returns the SSID and BSSID of the interface named iface,
	// such as en0.
	Network(iface string) Network
}
