# Windows Desktop icon assets

All consumers use `registry.js` with trusted icon IDs. `data.js` is generated
offline from these reviewed SVG files; it is not an extension-code loader.
Unknown IDs resolve to the inert `help` glyph. Decorative icons are hidden from
assistive technology; an icon button must carry its own accessible name.

`fluent/` contains exact selected Microsoft source bytes. Revision, paths and
hashes: [the pinned manifest](../../../../../../../third_party/fluentui-system-icons/manifest.json).
License and notice: [third-party record](../../../../../../../third_party/fluentui-system-icons/README.md).
The compiler converts non-empty fill/stroke colors to `currentColor` only in the
generated geometry representation. Regular and Filled are mapped centrally.

Seven additional source-owned Chat glyphs (send, reply, copy, attachment, emoji,
delete and microphone) follow the same compiled passive SVG boundary. The
microphone chooser sends existing audio files; it does not activate recording.

`custom/` contains original, flat NearMitra presentation artwork created for this
Windows UI: a connected-device infinity mark derived from the concept of the
existing `web/logo.png`, a matching assistant glyph and three empty/review-state
illustrations. These are vector presentation assets, not replacements for the
existing installer/app raster logo, hardware evidence or permission guarantees.
They follow the repository license and remain subject to visual review.

Run `python scripts/windows/compile-ui-icons.py` from the repository root to
verify and regenerate the frozen geometry catalog without network access.
Every runtime SVG/JS file also needs an explicit Go embed and URL/MIME entry.
README, tests, license manifests and build helpers are not public runtime assets.

The original Home reconstruction adds contextual connected-node, device, mode,
filter/play/light/workflow and status glyphs. Current source inventory:87 pinned
Fluent SVGs and21 custom vectors; no runtime network or icon-font dependency.
