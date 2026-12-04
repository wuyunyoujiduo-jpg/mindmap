// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Ocr",
    platforms: [.macOS(.v13)],
    products: [.library(name: "Ocr", type: .dynamic, targets: ["Ocr"])],
    dependencies: [],
    targets: [
        .target(name: "Ocr"),
    ],
    swiftLanguageModes: [.v5]
)
