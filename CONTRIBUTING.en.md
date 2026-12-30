[Deutsch](CONTRIBUTING.md) · **English**

# Contributing to Trofeo Studio

**1.5.0-dev** · Check new text, instructions and screenshots in both languages. Complete [acceptance testing](docs/TESTING.en.md) on Windows and Linux before release. Only link published downloads.

Branch from develop and open your PR against develop. Describe changes, tested platforms and remaining hardware checks. Include sample-data screenshots for UI changes. Maintain German and English controls and documentation together. Preserve configuration keys, identifiers and units.

## Local checks

Use Go from [go.mod](go.mod), Node.js, Python 3 and the [Linux dependencies](docs/Linux.en.md). CI uses Rust 1.91.1.

```sh
go vet ./...
go test -count=1 ./...
node --check web/i18n.js
node --check web/app.js
node --check web/editor.js
node --check web/setup.js
node --check web/system.js
python3 tools/ci_package.py test
```

With a C compiler on Linux run `go test -race ./...` and `bash linux/build.sh`. The [browser test](README.en.md#tests-and-documentation) requires Playwright and Chromium. Keep private profiles, media and diagnostics out of commits.

## Before merging

Repeat the relevant [checks](docs/TESTING.en.md). Distinguish simulations from physical hardware results. Test units, missing values, 0 RPM, global and local mappings. Check test, windows and linux jobs. Stable releases use main and prereleases use develop. A tag can [publish immediately](docs/RELEASE.en.md).
