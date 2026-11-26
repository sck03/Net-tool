# Third-party components

This project uses third-party libraries under their respective licenses. No product license has been selected for NetWorkbench itself; this review delivery does not grant a new license to third-party source code or vendor manuals.

Primary runtime dependencies:

| Component | Version | License |
|---|---|---|
| Wails | 2.17.1 | MIT |
| Vue | 3.5.45 | MIT |
| xterm.js (@xterm/xterm) | 6.0.0 | MIT |
| @xterm/addon-fit | 0.11.0 | MIT |
| @xterm/addon-search | 0.16.0 | MIT |
| golang.org/x/crypto | 0.58.0 | BSD-3-Clause |
| golang.org/x/sys | 0.50.0 | BSD-3-Clause |
| go.bug.st/serial | 1.8.0 | BSD-3-Clause |
| modernc.org/sqlite | 1.62.0 | BSD-3-Clause (SQLite core: public domain) |
| gofrs/flock | 0.13.2 | BSD-3-Clause |

The release packager collects exact Go module and npm package versions, available license files, and a CycloneDX component inventory. See `third-party/` and `sbom.cdx.json` inside the portable review ZIP. Inspect that generated inventory for transitive dependencies and upstream terms; the short table is not a replacement for their license texts.

Tabby, Windows Terminal, electerm and Tera Term were reviewed for product and architecture ideas. Their application source is not bundled or copied into this project. xterm.js and the two official addons are the incorporated terminal components. Vendor command syntax is recorded with source links and applicability notes, not a reproduction of entire vendor manuals.

Microsoft WebView2 Runtime and USB serial drivers are separately distributed under their providers' terms. Go, Node, npm, Python, Playwright and Pillow are development/test tools, not bundled application runtimes. Research snapshots of vendor/commercial documentation in `work/research` are excluded from release packages. No source from the researched commercial products was incorporated.
