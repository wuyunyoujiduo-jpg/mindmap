// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Syscal",
    platforms: [.macOS(.v13)],
    products: [.library(name: "Syscal", type: .dynamic, targets: ["Syscal"])],
    dependencies: [],
    targets: [
        .target(name: "Syscal"),
    ],
    swiftLanguageModes: [.v5]
)
