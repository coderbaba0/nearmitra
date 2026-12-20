# Microsoft Fluent UI System Icons — Windows SVG subset

Selected 24px Regular and active Filled SVGs come from the official
[Microsoft repository](https://github.com/microsoft/fluentui-system-icons) at
commit `acc9fdaa5aa29883ff9acf9b5c944c18d2eb7331`.
The exact upstream relative paths, URLs and SHA-256 hashes are in
[manifest.json](manifest.json). Original SVG bytes live once under
`apps/windows/internal/ui/web/assets/icons/fluent/`.

The upstream [MIT license](LICENSE) and [NOTICE](NOTICE) are preserved without
line-ending conversion. No npm, React, Flutter, font or runtime package was
installed. This subset is exclusively used by the Windows Desktop presentation.

The offline compiler `scripts/windows/compile-ui-icons.py` verifies source hashes
and a narrow SVG grammar, then emits trusted geometry for the centralized icon
registry. It changes non-empty source fill colors to `currentColor` in that
generated representation so dark/light/forced-color themes can inherit color;
the original upstream SVG files remain unchanged. No descriptors supply SVG
markup, paths, script, network URLs or executable icons. Keep this notice and
the applicable license with any future distribution; no release is approved here.
