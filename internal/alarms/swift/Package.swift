// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Alarms",
    platforms: [.macOS(.v13)],
    products: [.library(name: "Alarms", type: .dynamic, targets: ["Alarms"])],
    dependencies: [],
    targets: [
        .target(name: "Alarms"),
    ],
    swiftLanguageModes: [.v5]
)
