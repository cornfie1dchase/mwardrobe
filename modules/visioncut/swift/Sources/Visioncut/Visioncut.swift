import CoreImage
import Foundation
import ImageIO
import UniformTypeIdentifiers
import Vision

func makeCutout() throws -> any Cutout {
    VisionCutoutImpl()
}

final class VisionCutoutImpl: Cutout {
    private let ciContext = CIContext(options: [.useSoftwareRenderer: false])

    func supported() -> Bool {
        if #available(macOS 14.0, *) {
            return true
        }
        return false
    }

    func removeBackground(inputPath: String, outputPath: String) throws {
        guard #available(macOS 14.0, *) else {
            throw NSError(
                domain: "visioncut",
                code: 1,
                userInfo: [NSLocalizedDescriptionKey: "离线主体抠图需要 macOS 14.0 及以上版本"]
            )
        }

        let inURL = URL(fileURLWithPath: inputPath)
        guard let ciInput = CIImage(contentsOf: inURL) else {
            throw NSError(
                domain: "visioncut",
                code: 2,
                userInfo: [NSLocalizedDescriptionKey: "无法读取源图片文件"]
            )
        }

        let request = VNGenerateForegroundInstanceMaskRequest()
        let handler = VNImageRequestHandler(ciImage: ciInput, options: [:])
        try handler.perform([request])

        guard let result = request.results?.first else {
            throw NSError(
                domain: "visioncut",
                code: 3,
                userInfo: [NSLocalizedDescriptionKey: "未能从图片中识别出服装主体"]
            )
        }

        let instances = result.allInstances
        guard !instances.isEmpty else {
            throw NSError(
                domain: "visioncut",
                code: 4,
                userInfo: [NSLocalizedDescriptionKey: "未检测到可分离的前景单品"]
            )
        }

        let maskedBuffer = try result.generateMaskedImage(
            ofInstances: instances,
            from: handler,
            croppedToInstancesExtent: true
        )
        let maskedCI = CIImage(cvPixelBuffer: maskedBuffer)
        let extent = maskedCI.extent.integral
        guard extent.width > 0, extent.height > 0,
              let subjectCG = ciContext.createCGImage(maskedCI, from: extent) else {
            throw NSError(
                domain: "visioncut",
                code: 5,
                userInfo: [NSLocalizedDescriptionKey: "生成透明底单品图失败"]
            )
        }

        // Place trimmed subject centered on a balanced transparent canvas (6% padding)
        let pad = max(12, Int(Double(max(subjectCG.width, subjectCG.height)) * 0.06))
        let outW = subjectCG.width + pad * 2
        let outH = subjectCG.height + pad * 2

        let colorSpace = CGColorSpace(name: CGColorSpace.sRGB) ?? CGColorSpaceCreateDeviceRGB()
        guard let ctx = CGContext(
            data: nil,
            width: outW,
            height: outH,
            bitsPerComponent: 8,
            bytesPerRow: outW * 4,
            space: colorSpace,
            bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue
        ) else {
            throw NSError(
                domain: "visioncut",
                code: 6,
                userInfo: [NSLocalizedDescriptionKey: "创建输出画布失败"]
            )
        }
        ctx.interpolationQuality = .high
        ctx.draw(subjectCG, in: CGRect(x: pad, y: pad, width: subjectCG.width, height: subjectCG.height))

        guard let finalCG = ctx.makeImage() else {
            throw NSError(
                domain: "visioncut",
                code: 7,
                userInfo: [NSLocalizedDescriptionKey: "导出抠图结果失败"]
            )
        }

        let outURL = URL(fileURLWithPath: outputPath) as CFURL
        guard let dest = CGImageDestinationCreateWithURL(outURL, UTType.png.identifier as CFString, 1, nil) else {
            throw NSError(
                domain: "visioncut",
                code: 8,
                userInfo: [NSLocalizedDescriptionKey: "无法创建输出 PNG 文件"]
            )
        }
        CGImageDestinationAddImage(dest, finalCG, nil)
        if !CGImageDestinationFinalize(dest) {
            throw NSError(
                domain: "visioncut",
                code: 9,
                userInfo: [NSLocalizedDescriptionKey: "写入输出 PNG 失败"]
            )
        }
    }
}
