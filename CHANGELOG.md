# Changelog

All notable changes to this project will be documented in this file.

## [1.1.7](https://github.com/microsoft/kiota-serialization-json-go/compare/v1.1.6...v1.1.7) (2026-12-07)


### Bug Fixes

* preserve fractional seconds when serializing date-times ([f466ca6](https://github.com/microsoft/kiota-serialization-json-go/commit/f466ca6d438a3c5d44992e55120f24772e172704))
* preserve fractional seconds when serializing date-times ([5481420](https://github.com/microsoft/kiota-serialization-json-go/commit/54814200933304c3ca9c580965d8c0edfb9e68f3))
* preserve precision when reading int64 strings ([6059b9d](https://github.com/microsoft/kiota-serialization-json-go/commit/6059b9d1a04f21d5d3ccd0ebba953c2ca8bc67d5))
* preserve precision when reading int64 strings ([4d437a6](https://github.com/microsoft/kiota-serialization-json-go/commit/4d437a663337836fde7a84401ae743d424fbd8ee))
* return the first error from WriteAdditionalData ([bf806a4](https://github.com/microsoft/kiota-serialization-json-go/commit/bf806a4011707a1814c2ceccbad4fff02be69d4e))
* return the first error from WriteAdditionalData ([c027f8f](https://github.com/microsoft/kiota-serialization-json-go/commit/c027f8fbdfbfe30781124b5b93aedce26b41d250))

## [1.1.6](https://github.com/microsoft/kiota-serialization-json-go/compare/v1.1.5...v1.1.6) (2026-11-26)


### Bug Fixes

* escape JSON property names ([d427757](https://github.com/microsoft/kiota-serialization-json-go/commit/d427757d0e90f257889f55d6458562a8aec75df2))
* escape JSON property names ([7ea13b8](https://github.com/microsoft/kiota-serialization-json-go/commit/7ea13b8a95ba5a84e2a5ebcadc1f8ec1fec0d809)), closes [#244](https://github.com/microsoft/kiota-serialization-json-go/issues/244)
* read zone-less date-times with the offset of that date ([efc1767](https://github.com/microsoft/kiota-serialization-json-go/commit/efc1767711c086951ac8ac636e2b9dab752cb023))
* read zone-less date-times with the offset of that date ([4ce943d](https://github.com/microsoft/kiota-serialization-json-go/commit/4ce943d60a4623d87b6197adafa7f78297d8246f))

## [1.1.5](https://github.com/microsoft/kiota-serialization-json-go/compare/v1.1.4...v1.1.5) (2026-10-16)


### Bug Fixes

* preserve source strings when parsing timestamps ([c0223bd](https://github.com/microsoft/kiota-serialization-json-go/commit/c0223bd9d2f6f9f2cc1aa4c56666c29608506916))
* preserve source strings when parsing timestamps ([b666c8b](https://github.com/microsoft/kiota-serialization-json-go/commit/b666c8be53aee6c8b5f9fc616df8aa33edda416a))

## [1.1.4](https://github.com/microsoft/kiota-serialization-json-go/compare/v1.1.3...v1.1.4) (2026-06-26)


### Bug Fixes

* parse numbers encoded as JSON strings in numeric getters ([0ddeef7](https://github.com/microsoft/kiota-serialization-json-go/commit/0ddeef77146325840fd76b4fa825df3ce79c2140))
* parse numbers encoded as JSON strings in numeric getters ([3701719](https://github.com/microsoft/kiota-serialization-json-go/commit/3701719a47862f4f624d440f60b0ff4aa56905bd)), closes [#174](https://github.com/microsoft/kiota-serialization-json-go/issues/174)

## [1.1.3](https://github.com/microsoft/kiota-serialization-json-go/compare/v1.1.2...v1.1.3) (2026-06-16)


### Bug Fixes

* add default error cases to loadJsonTreeFromToken and fix BenchmarkObjectDeserialization ([e710afd](https://github.com/microsoft/kiota-serialization-json-go/commit/e710afdb38053408a48bc187831c4ce7dc7c9ac8))
* adds offending value to error message ([397c688](https://github.com/microsoft/kiota-serialization-json-go/commit/397c688c7e0b22239cfdbad9c8551e29005e34e2))
* consume the closing bracket to avoid invalid json ([fce18aa](https://github.com/microsoft/kiota-serialization-json-go/commit/fce18aa315011eee03586274415147a92820d941))
* improve json.Number parse error details in tokenToValue ([9ba66ee](https://github.com/microsoft/kiota-serialization-json-go/commit/9ba66ee86ce12cd572dc6ad8deb784efd13404da))
* preserve nested parse errors in untyped object parsing ([dc6d8c5](https://github.com/microsoft/kiota-serialization-json-go/commit/dc6d8c50d63f387437199814157f477ec501866d))
* validate the closing curly instead of discarding it ([f92f6c1](https://github.com/microsoft/kiota-serialization-json-go/commit/f92f6c1fff128dddc8c67b4f3a4159891165eb9d))


### Performance Improvements

* reduce parse node allocations when deserializing primitive types ([0754e54](https://github.com/microsoft/kiota-serialization-json-go/commit/0754e54fc19955ab39b91fae6f36f13350ae3c4b))
* reduce parse node allocations when deserializing primitive types ([f6e946b](https://github.com/microsoft/kiota-serialization-json-go/commit/f6e946ba8926848687c22031ca4ba47ae15fd139))

## [1.1.2](https://github.com/microsoft/kiota-serialization-json-go/compare/v1.1.1...v1.1.2) (2025-04-02)


### Bug Fixes

* removes common go dependency ([93eee3a](https://github.com/microsoft/kiota-serialization-json-go/commit/93eee3ae3298de814ea2a4d034a65aa925ccef41))
* removes common go dependency ([5c4a75c](https://github.com/microsoft/kiota-serialization-json-go/commit/5c4a75c9a22d47d2ae4ef82016526324f268169e))

## [1.1.1](https://github.com/microsoft/kiota-serialization-json-go/compare/v1.1.0...v1.1.1) (2025-03-24)


### Bug Fixes

* upgrades common go dependency to solve triming issues ([90291c0](https://github.com/microsoft/kiota-serialization-json-go/commit/90291c0a596279e3c45e2eb0cb814db19ce1df99))
* upgrades common go dependency to solve triming issues ([ce4848e](https://github.com/microsoft/kiota-serialization-json-go/commit/ce4848ed57426b7669e0587a6f2971cc923630ee))

## [1.1.0](https://github.com/microsoft/kiota-serialization-json-go/compare/v1.0.9...v1.1.0) (2025-03-13)


### Features

* upgrades required go version from go1.18 to go 1.22 ([22ec699](https://github.com/microsoft/kiota-serialization-json-go/commit/22ec69982c170452e7aa565465f4729effbe9695))

## [1.0.9](https://github.com/microsoft/kiota-serialization-json-go/compare/v1.0.8...v1.0.9) (2024-12-17)


### Bug Fixes

* changelog cleanup ([1c16092](https://github.com/microsoft/kiota-serialization-json-go/commit/1c1609263beb65dedf4793304411aa22e8cf768e))

## [1.0.8] - 2024-08-13

### Changed

- Modified how number values are derived, allowing values to be cast as the various types.

### Fixed

- Panicing when type is asserted to be what it isn't.

## [1.0.7] - 2024-02-29

### Added

- Adds support for serialization and deserialization untyped nodes.

## [1.0.6] - 2024-02-12

### Changed

- Fixes serilaization of `null` values in collections of Objects.

## [1.0.5] - 2024-01-10

### Changed

- Fixes some special character escaping when serializing strings to JSON. Previous incorrect escaping could lead to deserialization errors if old serialized data is read again.

## [1.0.4] - 2023-07-12

### Changed

- Fixes parsing time parsing without timezone information.

## [1.0.3] - 2023-06-28

### Changed

- Fixes serialization of composed types for scalar values.

## [1.0.2] - 2023-06-14

- Safely serialize null values in collections of Objects, Enums or primitives.

### Changed

## [1.0.1] - 2023-05-25

- Fixes bug where slices backing data from `GetSerializedContent` could be overwritten before they were used but after `JsonSerializationWriter.Close()` was called.

### Added

## [1.0.0] - 2023-05-04

### Changed

- GA Release.

## [0.9.3] - 2023-04-24

### Changed

- Use buffer pool for `JsonSerializationWriter`.

## [0.9.2] - 2023-04-17

### Changed

- Improve `JsonSerializationWriter` serialization performance.

## [0.9.1] - 2023-04-05

### Added

- Improve error messaging for serialization error.

## [0.9.0] - 2023-03-30

### Added

- Add Unmarshal and Marshal helpers.

## [0.8.3] - 2023-03-20

### Added

- Validates json content before parsing.

## [0.8.2] - 2023-03-01

### Added

- Fixes bug that returned `JsonParseNode` as value for nested maps when `GetRawValue` is called.

## [0.8.1] - 2023-02-20

### Added

- Fixes bug that returned `JsonParseNode` as value for collections when `GetRawValue` is called.

## [0.8.0] - 2023-01-23

### Added

- Added support for backing store.

## [0.7.2] - 2022-09-29

### Changed

- Fix: Bug on GetRawValue results to invalid memory address when server responds with a `null` on the request body field.

## [0.7.1] - 2022-09-26

### Changed

- Fixed method name for write any value.

## [0.7.0] - 2022-09-22

### Added

- Implement additional serialization method `WriteAnyValues` and parse method `GetRawValue`.

## [0.6.0] - 2022-09-02

### Added

- Added support for composed types serialization.

## [0.5.6] - 2022-09-02

- Upgrades abstractions and yaml dependencies.

### Added

## [0.5.5] - 2022-07-12

- Fixed bug where string literals of `\t` and `\r` would result in generating an invalid JSON.

### Changed

## [0.5.4] - 2022-06-30

### Changed

- Fixed a bug where a backslash in a string would result in an invalid payload.

## [0.5.3] - 2022-06-09

### Changed

- Fixed a bug where new lines in string values would not be escaped generating invalid JSON.

## [0.5.2] - 2022-06-07

### Changed

- Upgrades abstractions and yaml dependencies.

## [0.5.1] - 2022-05-30

### Changed

- Updated supported types for Additional Data, unsupported types now throwing an error instead of ignoring.
- Changed logic that trims excessive commas to be called only once on serialization.

## [0.5.0] - 2022-05-26

### Changed

- Updated reference to abstractions to support enum responses.

## [0.4.0] - 2022-05-19

### Changed

- Upgraded abstractions version.

## [0.3.2] - 2022-05-11

### Changed

- Serialization writer close method now clears the internal array and can be used to reset the writer.

## [0.3.1] - 2022-05-03

### Changed

- Fixed an issue where quotes in string values would not be escaped. #11
- Fixed an issue where int64 and byte values would get a double key. #12, #13

## [0.3.0] - 2022-04-19

### Changed

- Upgraded abstractions to 0.4.0.
- Upgraded to go 18.

## [0.2.1] - 2022-04-14

### Changed

- Fixed a bug where dates, date only, time only and duration would not serialize properly.

## [0.2.0] - 2022-04-04

### Changed

- Breaking: simplifies the field deserializers.

## [0.1.0] - 2022-03-30

### Added

- Initial tagged release of the library.
