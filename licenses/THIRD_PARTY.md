# Third-party notices

scrcpy GUI is an independent Windows frontend. It is not an official Genymobile product and is not affiliated with the projects listed below.

## External runtime

[scrcpy](https://github.com/Genymobile/scrcpy) is developed by Genymobile and contributors and is licensed under [Apache-2.0](https://github.com/Genymobile/scrcpy/blob/v5.0.1/LICENSE).

scrcpy GUI does not distribute scrcpy, ADB, FFmpeg, SDL, libusb, the scrcpy server, or their runtime archives. Install the official Windows package separately and select its extracted directory in the app. Keep that package's files, licenses, and notices together. The MIT license for scrcpy GUI does not replace the licenses of an external installation.

See [Licensing and packaging](docs/LICENSING.md) for the reviewed sources and packaging policy.

## Components shipped with scrcpy GUI

| Component | Use | License notice |
| --- | --- | --- |
| [go-webview2](https://github.com/jchv/go-webview2) | Windows WebView2 bindings | [MIT](licenses/go-webview2.txt) |
| [go-winloader](https://github.com/jchv/go-winloader) | Embedded WebView2 loader support | [Notice](licenses/go-winloader.txt) |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | Windows API helpers | [BSD-style](licenses/golang-x-sys.txt) |
| Microsoft WebView2Loader SDK | Runtime loader | [SDK terms](licenses/WebView2Loader.txt) |
| [Plus Jakarta Sans](https://github.com/tokotype/PlusJakartaSans) | Embedded UI font | [SIL Open Font License 1.1](licenses/PlusJakartaSans.txt) |
| [Lucide](https://lucide.dev/) | Copy icon and app icon artwork | [ISC and Feather MIT notices](licenses/Lucide.txt) |
| [Go](https://go.dev/) | Compiled runtime | [BSD-style](licenses/Go.txt) |

The app icon is a rendering of Lucide's monitor-smartphone artwork. Font copyright and license notices are retained. Microsoft supplies the WebView2 Evergreen Runtime separately; scrcpy GUI includes only the loader SDK component.

The compiled app embeds these notices and writes copies to `%APPDATA%\scrcpy-gui\licenses`. scrcpy GUI's own source is covered by [MIT](LICENSE). Third-party components keep their original licenses.
