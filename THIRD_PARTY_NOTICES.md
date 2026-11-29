# Third-party notices

lean-sdd vendors one third-party work and used one third-party tool to make its diagrams.

## asd-ste100 (vendored)

The linter in `scripts/vendor/asd-ste100/` is a vendored copy of the `ste-lint.py` script from
[danyuchn/asd-ste100-skill](https://github.com/danyuchn/asd-ste100-skill) by Dustin Yuchen Teng,
MIT license. The README of that project is omitted from the vendored copy. The license file is
kept at `scripts/vendor/asd-ste100/LICENSE`. Its full text follows.

```text
MIT License

Copyright (c) 2026 Dustin Yuchen Teng

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## archify (diagram tool)

The four diagrams in `assets/` were made with [archify](https://github.com/tt-a1i/archify)
3.0.1. The archify copy used here carries an MIT license with the lines "Copyright (c) 2026 tt-a1i
(Archify)" and "Copyright (c) 2025 Cocoon AI". The upstream repository lists Apache-2.0 as its
license on 2026-10-27. lean-sdd bundles no archify code. The diagram sources are in
`docs/diagrams/`.
