import SwiftUI
import UniformTypeIdentifiers

struct ContentView: View {
    @StateObject private var model = DemuxModel()

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    Text(model.status)
                        .font(.body)
                        .fixedSize(horizontal: false, vertical: true)
                    Button("Choose a file") { model.picking = true }
                        .buttonStyle(.borderedProminent)
                        .frame(maxWidth: .infinity)
                    if !model.fileName.isEmpty {
                        Text(model.fileName)
                            .font(.headline)
                            .lineLimit(2)
                        if !model.durationText.isEmpty || model.chapterCount > 0 {
                            Text("\(model.durationText) · \(model.chapterCount) chapters")
                                .font(.subheadline)
                                .foregroundStyle(.secondary)
                        }
                    }
                    ForEach(model.streams) { stream in
                        Toggle(isOn: binding(stream.index)) {
                            VStack(alignment: .leading, spacing: 2) {
                                Text("\(stream.kind) \(stream.index)")
                                Text(stream.codec)
                                    .font(.footnote)
                                    .foregroundStyle(.secondary)
                            }
                        }
                        .disabled(model.busy)
                    }
                    Toggle("Include chapters", isOn: $model.chaptersOn)
                        .disabled(model.busy)
                    Button("Demux") { model.demux() }
                        .buttonStyle(.borderedProminent)
                        .frame(maxWidth: .infinity)
                        .disabled(model.busy || model.streams.isEmpty)
                    Button("Remux to MKV") { model.remux() }
                        .buttonStyle(.bordered)
                        .frame(maxWidth: .infinity)
                        .disabled(model.busy || model.streams.isEmpty)
                    if model.busy {
                        ProgressView()
                            .frame(maxWidth: .infinity)
                    }
                }
                .padding(20)
            }
            .navigationTitle("muKsMaTT")
            .navigationBarTitleDisplayMode(.large)
        }
        .fileImporter(isPresented: $model.picking, allowedContentTypes: [.movie, .mpeg4Movie, .data, .item], allowsMultipleSelection: false) { result in
            if case .success(let urls) = result, let url = urls.first {
                model.load(url: url)
            }
        }
    }

    private func binding(_ index: Int) -> Binding<Bool> {
        Binding(
            get: { model.selected.contains(index) },
            set: { on in
                if on { model.selected.insert(index) } else { model.selected.remove(index) }
            }
        )
    }
}
