# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.9.0] - 2026-12-30

### Fixed
- A sound of 24 bits is read, as Ikemen GO v1.0.0 reads it: two sounds of its own lifebar (`fight.snd`, 21,0 and 21,1, the levels of the power bar) are, and were refused. `PCM` keeps the 16 high bits. A sound added with `Document.AddSound` must still be of 8 or 16 bits.

## [0.8.0] - 2026-12-24

### Fixed
- A sound is read as Ikemen GO reads it (beep's `wav.Decode`, `src/sound.go` `readSound`): the RIFF chunks are read up to the first `data` chunk and what follows is never read, a data chunk the file cuts plays what the file has, and 16-bit data of an odd size plays its whole frames. On the 496 `.snd` files of a real collection (54,309 sounds), 209 sounds were refused for a cut `LIST`/`ID3` chunk after complete audio, a cut data chunk or odd-sized data; now 4 are (3 that are not RIFF, 1 with no `data` chunk). A sound added with `Document.AddSound` must still be a well-formed WAV.
- `Rayman/rayman.snd` of that collection is not a sound file (its first 12 bytes are zeros, followed by a list of names); its `.def` has `sound` commented out, and Ikemen GO would refuse it with "Unrecognized SND file, invalid header".

### Added
- `TestCorpus_DecodeEverySound` (`SND_CORPUS_DIR`) counts the sounds refused, by reason.

### Added
- `FuzzSoundSets` (`ReadV1Set`, `ReadV2Set`, `ParseDocument` and its byte-exact write back); the fuzz targets run for 20 s each on CI. A 30 s run of each target and declared counts of up to 4 billion sounds found nothing to correct.

## [0.7.2] - 2026-11-17

### Security

- A malformed or hostile sound file can no longer exhaust memory (for example in a browser): sizes a file announces are never trusted beyond what it actually contains, and a sound table that loops back on itself is refused with a clear error. Real MUGEN and Ikemen GO files read exactly as before.

## [0.7.1] - 2026-11-06

### Fixed

- Adding a sound with a group or sample number too large for the file format is now refused with a clear error. Before, the number was silently cut down when saving, which could create a second sound under a number that already existed.
- The WebAssembly build now accepts an external audio file returned as a Node `Buffer`, not only as a plain byte array.

## [0.7.0] - 2026-11-06

### Added

- Sounds can now be added to, replaced in and removed from a `.snd` file, in Go and from the WebAssembly build. The audio must be plain 8-bit or 16-bit PCM WAV; anything else is refused with a clear error rather than converted. Everything else in the file is kept as it was.

## [0.6.0] - 2026-11-06

### Added

- A `.snd` file can now be opened as a whole document and saved again byte for byte, even when it carries extra bytes between or after the sounds. Replacing one sound's audio changes only that sound and the positions that have to move. Checked against nearly 500 real character files.

## [0.5.0] - 2026-11-06

### Added

- A `.snd` v2 sound file can now be loaded into memory and written back out. A sound that points at an external audio file stays a reference and is not copied into the file. A set that cannot be read back as written (two sounds with the same group and sample, an empty sound, audio that is not WAV, or a bad external file name) is refused with a clear error.

## [0.4.0] - 2026-11-03

### Added

- A `.snd` v1 sound file can now be loaded into memory and written back out. A real, untouched file is re-written byte for byte, including its header comment: checked against nearly 500 real character files.

## [0.3.1] - 2026-09-25

### Fixed

- Fixed reading a `.snd` v1 file's sound index: most sounds sharing a group with more than a couple of samples were being read under the wrong sample number, silently colliding several distinct sounds onto the same index. Confirmed against a large corpus of real character files (99.8% of files, 72% of sound entries affected) and fixed to match how real files actually store this data.

## [0.3.0] - 2026-09-24

### Added

- A `.snd` sound can now be decoded without knowing ahead of time whether the file is v1 or v2 — the version is auto-detected the same way the file format's other tooling already does. This is also what powers a new WebAssembly build (`snd.wasm` + `wasm_exec.js`): any JS host (a browser, a game engine's scripting layer) can decode a sound directly, with no Go toolchain of its own, including resolving a v2 sound's external-audio-file extension via a caller-supplied callback. A GitHub Actions workflow publishes both files as release assets on every tagged release, gated on a real smoke test of the built artifact.

## [0.2.0] - 2026-09-24

### Added

- Read a `.snd` v2 file's header and sound table, keyed by `(group, sample)`, and decode each entry's embedded audio to raw PCM samples, the same as v1. A v2 entry can also use Ikemen GO's own extension letting it point at an external audio file instead of embedding samples: given a caller-supplied opener for resolving that file's bytes (this library never touches the filesystem or network itself, to stay usable from a browser), the referenced file's audio decodes exactly like an embedded entry. A missing, unresolvable, or unsupported-format external file returns a descriptive error naming the entry and the path, never a panic or silent empty audio. Validated against a real, unmodified community `.snd` file; no real character using the external-file-reference extension could be found, so that case is validated against a clearly-marked synthetic reference pointing at real, unmodified audio instead.

## [0.1.0] - 2026-09-23

### Added

- Read a `.snd` v1 file's header and sound table, keyed by `(group, sample)`, and decode each entry's embedded audio to raw PCM samples. Malformed headers or truncated sample data return a descriptive error naming the offending entry instead of panicking or producing silently wrong audio. Validated against real, unmodified community `.snd` files. ADPCM-encoded entries are not supported — real files and Ikemen GO's own reference sound loader only ever use plain PCM, so this is a documented, permanent scope cut rather than unverifiable speculative code.

[Unreleased]: https://github.com/openkakutou/snd/compare/v0.9.0...HEAD
[0.9.0]: https://github.com/openkakutou/snd/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/openkakutou/snd/compare/v0.7.2...v0.8.0
[0.7.2]: https://github.com/openkakutou/snd/compare/v0.7.1...v0.7.2
[0.7.1]: https://github.com/openkakutou/snd/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/openkakutou/snd/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/openkakutou/snd/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/openkakutou/snd/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/openkakutou/snd/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/openkakutou/snd/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/openkakutou/snd/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/openkakutou/snd/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/openkakutou/snd/releases/tag/v0.1.0
