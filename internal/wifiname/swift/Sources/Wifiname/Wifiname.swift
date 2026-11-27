import CoreLocation
import CoreWLAN
import Foundation

// The implementation of package wifiname on macOS.

@MainActor func makeReader() throws -> any Reader { NativeReader() }

final class NativeReader: NSObject, Reader, CLLocationManagerDelegate {
    // Kept for the app's lifetime: releasing the manager cancels its
    // prompt. Made on the main thread, as the interface runs there.
    private let manager = CLLocationManager()

    override init() {
        super.init()
        manager.delegate = self
    }

    func requestAccess() {
        if manager.authorizationStatus == .notDetermined {
            manager.requestWhenInUseAuthorization()
        }
    }

    func access() -> Access {
        switch manager.authorizationStatus {
        case .notDetermined: return .accessNotDetermined
        case .restricted: return .accessRestricted
        case .denied: return .accessDenied
        default: return .accessAuthorized
        }
    }

    func network(iface: String) -> Network {
        let i = CWWiFiClient.shared().interface(withName: iface)
        return Network(ssid: i?.ssid() ?? "", bssid: i?.bssid() ?? "")
    }
}
