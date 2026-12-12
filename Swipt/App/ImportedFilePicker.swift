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
        background {
            ImportedFilePicker(isPresented: isPresented, onCompletion: onCompletion)
                .frame(width: 0, height: 0)
        }
        #else
        fileImporter(isPresented: isPresented, allowedContentTypes: [.item, .content], onCompletion: onCompletion)
        #endif
    }
}

#if os(iOS)
struct ImportedFilePicker: UIViewControllerRepresentable {
    @Binding var isPresented: Bool
    let onCompletion: (Result<URL, any Error>) -> Void

    func makeUIViewController(context: Context) -> Controller { Controller() }

    func updateUIViewController(_ controller: Controller, context: Context) {
        controller.presentation = $isPresented
        controller.onCompletion = onCompletion
        controller.presentPickerIfNeeded()
    }

    static func dismantleUIViewController(_ controller: Controller, coordinator: ()) {
        controller.onCompletion = nil
        controller.picker?.dismiss(animated: false)
    }

    // Retain the delegate in the presenting view, independently of the picker's dismissal.
    @MainActor
    final class Controller: UIViewController, UIDocumentPickerDelegate, UIAdaptivePresentationControllerDelegate {
        var presentation: Binding<Bool>?
        var onCompletion: ((Result<URL, any Error>) -> Void)?
        fileprivate var picker: UIDocumentPickerViewController?
        private var finishing = false
        private let logger = Logger(subsystem: Bundle.main.bundleIdentifier ?? "Swipt", category: "file-import")

        override func viewDidAppear(_ animated: Bool) {
            super.viewDidAppear(animated)
            presentPickerIfNeeded()
        }

        func presentPickerIfNeeded() {
            guard presentation?.wrappedValue == true, viewIfLoaded?.window != nil,
                  picker == nil, presentedViewController == nil, !finishing else { return }
            let picker = UIDocumentPickerViewController(forOpeningContentTypes: [.item, .content], asCopy: true)
            picker.allowsMultipleSelection = false
            picker.shouldShowFileExtensions = true
            picker.delegate = self
            self.picker = picker
            present(picker, animated: true)
            picker.presentationController?.delegate = self
        }

        func documentPicker(_ controller: UIDocumentPickerViewController, didPickDocumentsAt urls: [URL]) {
            logger.info("Document picker returned \(urls.count) file(s)")
            guard let file = urls.first else {
                finish(.failure(CocoaError(.fileReadUnknown)))
                return
            }
            finish(.success(file))
        }

        func documentPickerWasCancelled(_ controller: UIDocumentPickerViewController) {
            logger.info("Document picker cancelled")
            finish(nil)
        }

        func presentationControllerDidDismiss(_ presentationController: UIPresentationController) {
            finish(nil)
        }

        private func finish(_ result: Result<URL, any Error>?) {
            guard let picker, !finishing else { return }
            finishing = true
            let completed = { [weak self] in
                guard let self else { return }
                self.picker = nil
                self.presentation?.wrappedValue = false
                self.finishing = false
                if let result { self.onCompletion?(result) }
            }
            // UIDocumentPicker may already be dismissing when its delegate is called.
            if picker.isBeingDismissed, let transition = picker.transitionCoordinator {
                transition.animate(alongsideTransition: nil) { _ in completed() }
            } else if picker.presentingViewController != nil {
                picker.dismiss(animated: true, completion: completed)
            } else {
                completed()
            }
        }
    }
}
#endif
