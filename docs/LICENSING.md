# Licensing and packaging

## scrcpy GUI

The Windows frontend, including its original Go and UI code, is released under the [MIT License](../LICENSE). Copyright and license notices for embedded components are retained under [licenses](../licenses) and listed in [THIRD_PARTY.md](../THIRD_PARTY.md).

## scrcpy

The official scrcpy repository uses [Apache License 2.0](https://github.com/Genymobile/scrcpy/blob/v5.0.1/LICENSE). Section 4 permits redistribution subject to its conditions, including providing the license, marking modified files, retaining applicable notices, and including relevant NOTICE attribution where required. Apache-2.0 is not a blanket prohibition on bundling.

This project deliberately keeps scrcpy as an external installation. The repository and scrcpy GUI release assets do not contain scrcpy executables, its server, ADB, supporting DLLs, or runtime ZIP files. scrcpy GUI starts the user's selected executable as a separate process.

Download scrcpy only from the [official Genymobile repository](https://github.com/Genymobile/scrcpy) and follow its [Windows installation instructions](https://github.com/Genymobile/scrcpy/blob/v5.0.1/doc/windows.md). Extract the full package and preserve the license files and notices supplied with it. The dependencies in that package remain governed by their own licenses.

## Embedded assets

Plus Jakarta Sans by Tokotype is embedded under the SIL Open Font License 1.1. Lucide artwork retains its ISC and applicable Feather MIT notices. Go dependencies, the compiled Go runtime and the Microsoft WebView2Loader SDK retain their supplied license notices. The WebView2 Evergreen Runtime is a separate Microsoft installation.

## Release checks

Before a release, verify that only the scrcpy GUI executable and its checksum are attached. Do not attach a scrcpy download, copy runtime files into the source tree, or include private SSH keys or credentials. The app writes its own component notices to `%APPDATA%\scrcpy-gui\licenses` and does not modify the selected scrcpy folder.

## Sources reviewed

- [scrcpy v5.0.1 license, including section 4](https://github.com/Genymobile/scrcpy/blob/v5.0.1/LICENSE)
- [Official scrcpy README](https://github.com/Genymobile/scrcpy/blob/v5.0.1/README.md)
- [Official Windows distribution instructions](https://github.com/Genymobile/scrcpy/blob/v5.0.1/doc/windows.md)
- [Plus Jakarta Sans license](https://github.com/google/fonts/blob/main/ofl/plusjakartasans/OFL.txt)
- [Lucide license](https://lucide.dev/license)
- [WebView2 distribution guidance](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/distribution)

Font notice updated on 2026-12-08. Runtime packaging sources reviewed on 2026-12-07. This document records the project's packaging policy and upstream terms; it does not replace any component's license.
