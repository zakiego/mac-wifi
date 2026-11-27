// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Wifiname",
    platforms: [.macOS(.v13)],
    products: [.library(name: "Wifiname", type: .dynamic, targets: ["Wifiname"])],
    dependencies: [],
    targets: [
        .target(name: "Wifiname", linkerSettings: [
            .linkedFramework("CoreLocation"),
            .linkedFramework("CoreWLAN"),
        ]),
    ],
    swiftLanguageModes: [.v5]
)
