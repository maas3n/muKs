import Foundation

struct MediaStream: Identifiable {
    let index: Int
    let kind: String
    let codec: String
    var id: Int { index }
}

final class DemuxModel: ObservableObject {
    @Published var fileName = ""
    @Published var streams: [MediaStream] = []
    @Published var selected: Set<Int> = []
    @Published var status = "Choose a movie file. Remux, demux, and chapters use FFmpeg. eac3to does not run on iPhone."
    @Published var busy = false
    @Published var picking = false
    @Published var chaptersOn = true
    @Published var chapterCount = 0
    @Published var durationText = ""
    private var sourcePath = ""

    func load(url: URL) {
        let access = url.startAccessingSecurityScopedResource()
        defer { if access { url.stopAccessingSecurityScopedResource() } }
        let folder = documents().appendingPathComponent("Inbox", isDirectory: true)
        try? FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        let dest = folder.appendingPathComponent(url.lastPathComponent)
        try? FileManager.default.removeItem(at: dest)
        do {
            try FileManager.default.copyItem(at: url, to: dest)
        } catch {
            status = error.localizedDescription
            return
        }
        sourcePath = dest.path
        fileName = url.lastPathComponent
        var raw = [IosStream](repeating: IosStream(), count: 64)
        var err = [CChar](repeating: 0, count: 512)
        var chapters: Int32 = 0
        var duration: Int64 = 0
        let count = raw.withUnsafeMutableBufferPointer { buffer in
            ios_probe(dest.path, buffer.baseAddress, Int32(buffer.count), &chapters, &duration, &err, err.count)
        }
        if count < 0 {
            streams = []
            status = String(cString: err)
            return
        }
        streams = (0..<Int(count)).map { offset in
            let item = raw[offset]
            let kind: String
            switch item.kind {
            case 1: kind = "Video"
            case 2: kind = "Audio"
            case 3: kind = "Subtitle"
            default: kind = "Other"
            }
            return MediaStream(index: Int(item.index), kind: kind, codec: codecName(item))
        }
        selected = Set(streams.map(\.index))
        chapterCount = Int(chapters)
        durationText = formatDuration(duration)
        status = "\(streams.count) streams, \(chapterCount) chapters. Pick the ones to copy."
    }

    func demux() { run(remux: false) }
    func remux() { run(remux: true) }

    private func run(remux: Bool) {
        guard !sourcePath.isEmpty, !busy else { return }
        let indexes: [Int32] = streams.map(\.index).filter { selected.contains($0) }.map(Int32.init)
        if indexes.isEmpty {
            status = "Select at least one stream."
            return
        }
        busy = true
        let source = sourcePath
        let name = fileName
        let keepChapters: Int32 = chaptersOn ? 1 : 0
        status = remux ? "Remuxing with FFmpeg…" : "Demuxing with FFmpeg…"
        DispatchQueue.global(qos: .userInitiated).async {
            var err = [CChar](repeating: 0, count: 512)
            let folder = self.outputFolder(remux: remux, name: name)
            let result: Int32
            if remux {
                let mkv = folder.appendingPathComponent("remux.mkv").path
                result = indexes.withUnsafeBufferPointer { buffer in
                    ios_remux(source, mkv, buffer.baseAddress, Int32(indexes.count), keepChapters, &err, err.count)
                }
            } else {
                result = indexes.withUnsafeBufferPointer { buffer in
                    ios_demux(source, folder.path, buffer.baseAddress, Int32(indexes.count), keepChapters, &err, err.count)
                }
            }
            let message = result == 0 ? "Done. Files are in the Files app, under On My iPhone → muKsMaTT. ffmpeg.log.txt is next to them." : String(cString: err)
            DispatchQueue.main.async {
                self.busy = false
                self.status = message
            }
        }
    }

    private func formatDuration(_ ms: Int64) -> String {
        if ms <= 0 { return "" }
        let total = ms / 1000
        return String(format: "%d:%02d:%02d", total / 3600, (total / 60) % 60, total % 60)
    }

    private func codecName(_ stream: IosStream) -> String {
        var copy = stream
        return withUnsafePointer(to: &copy.codec) { pointer in
            pointer.withMemoryRebound(to: CChar.self, capacity: 64) { rebound in
                String(cString: rebound)
            }
        }
    }

    private func documents() -> URL {
        FileManager.default.urls(for: .documentDirectory, in: .userDomainMask)[0]
    }

    private func outputFolder(remux: Bool, name: String) -> URL {
        let stem = (name as NSString).deletingPathExtension
        let safe = stem.isEmpty ? "output" : stem
        let folder = documents().appendingPathComponent(remux ? "Remux/\(safe)" : "Demux/\(safe)", isDirectory: true)
        try? FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        return folder
    }
}
