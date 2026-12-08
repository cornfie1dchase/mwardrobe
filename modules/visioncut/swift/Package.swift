// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Visioncut",
    platforms: [.macOS(.v13)],
    products: [.library(name: "Visioncut", type: .dynamic, targets: ["Visioncut"])],
    dependencies: [],
    targets: [
        .target(name: "Visioncut"),
    ],
    swiftLanguageModes: [.v5]
)
