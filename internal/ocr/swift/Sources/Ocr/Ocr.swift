import Foundation
import Vision

// The words of a picture, read by Vision on the computer itself: the
// accurate level, Chinese first, then English, and the language's own
// correction. Vision's requests are synchronous and may run on any thread:
// Go calls Read from a goroutine of its own.

func makeReader() throws -> any Reader { VisionReader() }

final class VisionReader: Reader {
    func read(path: String) throws -> String {
        let request = VNRecognizeTextRequest()
        request.recognitionLevel = .accurate
        request.usesLanguageCorrection = true
        request.recognitionLanguages = ["zh-Hans", "zh-Hant", "en-US"]
        let handler = VNImageRequestHandler(url: URL(fileURLWithPath: path), options: [:])
        try handler.perform([request])
        let lines = (request.results ?? []).compactMap { $0.topCandidates(1).first?.string }
        return lines.joined(separator: "\n")
    }
}
