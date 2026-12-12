import SwiftUI
import UniformTypeIdentifiers
#if os(iOS)
import UIKit
import os
#endif

extension View {
    func importedFilePicker(
        isPresented: Binding<Bool>,
        onCompletion: @escaping (Result<URL, any Error>) -> Void
    ) -> some View {
        #if os(iOS)
        modifier(ImportedFilePickerModifier(isPresented: isPresented, onCompletion: onCompletion))
        #else
        fileImporter(isPresented: isPresented, allowedContentTypes: [.item, .content], onCompletion: onCompletion)
        #endif
    }
}

#if os(iOS)
private struct ImportedFilePickerModifier: ViewModifier {
    @Binding var isPresented: Bool
    let onCompletion: (Result<URL, any Error>) -> Void
    @State private var pendingFile: URL?

    func body(content: Content) -> some View {
        content.sheet(isPresented: $isPresented, onDismiss: pickerDismissed) {
            ImportedFilePicker { file in
                pendingFile = file
                isPresented = false
            }
            .ignoresSafeArea()
        }
    }

    private func pickerDismissed() {
        // Present the import preview only after the document picker has left the screen.
        guard let file = pendingFile else { return }
        pendingFile = nil
        onCompletion(.success(file))
    }
}

struct ImportedFilePicker: UIViewControllerRepresentable {
    let onSelection: (URL?) -> Void

    func makeCoordinator() -> Coordinator {
        Coordinator(onSelection: onSelection)
    }

    func makeUIViewController(context: Context) -> UIDocumentPickerViewController {
        // Import a system-managed copy instead of opening another app's document in place.
        let picker = UIDocumentPickerViewController(forOpeningContentTypes: [.item, .content], asCopy: true)
        picker.allowsMultipleSelection = false
        picker.shouldShowFileExtensions = true
        picker.delegate = context.coordinator
        return picker
    }

    func updateUIViewController(_ picker: UIDocumentPickerViewController, context: Context) {}

    @MainActor
    final class Coordinator: NSObject, UIDocumentPickerDelegate {
        private let onSelection: (URL?) -> Void
        private var completed = false
        private let logger = Logger(subsystem: Bundle.main.bundleIdentifier ?? "Swipt", category: "file-import")

        init(onSelection: @escaping (URL?) -> Void) {
            self.onSelection = onSelection
        }

        func documentPicker(_ controller: UIDocumentPickerViewController, didPickDocumentsAt urls: [URL]) {
            guard !completed else { return }
            completed = true
            logger.info("Document picker returned \(urls.count) file(s)")
            onSelection(urls.first)
        }

        func documentPickerWasCancelled(_ controller: UIDocumentPickerViewController) {
            guard !completed else { return }
            completed = true
            logger.info("Document picker cancelled")
            onSelection(nil)
        }
    }
}
#endif
