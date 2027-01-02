# Changelog

## [0.6.4](https://github.com/go-python/gopy/compare/v0.6.3...v0.6.4) (2027-01-02)


### Documentation

* remove the obsolete AppVeyor badge ([#436](https://github.com/go-python/gopy/issues/436)) ([b5eb399](https://github.com/go-python/gopy/commit/b5eb39905793740aee078063fc9a13de1a6f9153))

## [0.6.3](https://github.com/go-python/gopy/compare/v0.6.2...v0.6.3) (2026-12-29)


### Bug Fixes

* do not crash when creating Python bytes from a 0-length Golang bytes ([#394](https://github.com/go-python/gopy/issues/394)) ([441c8d7](https://github.com/go-python/gopy/commit/441c8d7d7c02352b66c8add5df964686650dc1f0))
* flaky memory leak check in cstrings test ([#431](https://github.com/go-python/gopy/issues/431)) ([b656f6d](https://github.com/go-python/gopy/commit/b656f6d0d772da64708e33d067d73b5d937a69e5))
* skip CI runs 'release-please' changes ([#434](https://github.com/go-python/gopy/issues/434)) ([494bf53](https://github.com/go-python/gopy/commit/494bf5367891b73cf318d026374d5e77a0d3aa83))
* update all github actions/workflows. ([#429](https://github.com/go-python/gopy/issues/429)) ([7656308](https://github.com/go-python/gopy/commit/76563080ee488d13f2e0333a1bf7bf8752344b21))

## [0.6.2](https://github.com/go-python/gopy/compare/v0.6.1...v0.6.2) (2026-12-26)


### Bug Fixes

* pin darwin to macos-latest ([#426](https://github.com/go-python/gopy/issues/426)) ([f77b4af](https://github.com/go-python/gopy/commit/f77b4af122037687daf13805647acf38269502ad))

## [0.6.1](https://github.com/go-python/gopy/compare/v0.6.0...v0.6.1) (2026-12-01)


### Bug Fixes

* proper GIL handling, increase testing for symbols & complex numbers ([#401](https://github.com/go-python/gopy/issues/401)); callback exceptions are still swallowed, see [#423](https://github.com/go-python/gopy/issues/423) ([48831f8](https://github.com/go-python/gopy/commit/48831f847a1ff01797c83d52e06d4b883a6129f6))

## [0.6.0](https://github.com/go-python/gopy/compare/v0.5.3...v0.6.0) (2026-11-05)


### Features

* allow opt-in for new backends ([#409](https://github.com/go-python/gopy/issues/409)) ([9c926ce](https://github.com/go-python/gopy/commit/9c926ce1e19b36233e8b8993b847836a26ccc01a))

## [0.5.3](https://github.com/go-python/gopy/compare/v0.5.2...v0.5.3) (2026-11-05)


### Bug Fixes

* keep the working directory after `gopy pkg` & `gopy exe` ([#416](https://github.com/go-python/gopy/issues/416)) ([af0b230](https://github.com/go-python/gopy/commit/af0b230e7defcae8126674576c7fcdbbfc8d4ce9))

## [0.5.2](https://github.com/go-python/gopy/compare/v0.5.1...v0.5.2) (2026-11-05)


### Bug Fixes

* make the generated Makefile build an importable module ([#415](https://github.com/go-python/gopy/issues/415)) ([d81ecee](https://github.com/go-python/gopy/commit/d81ecee23808ff895153276dfeba647af7e83731))

## [0.5.1](https://github.com/go-python/gopy/compare/v0.5.0...v0.5.1) (2026-11-01)


### Bug Fixes

* add coverage target and CI coverage summary ([#411](https://github.com/go-python/gopy/issues/411)) ([67e890d](https://github.com/go-python/gopy/commit/67e890dea771048b1c838caaa3389f777add1f22))

## [0.5.0](https://github.com/go-python/gopy/compare/v0.4.10...v0.5.0) (2026-08-25)


### Features

* add '3.12' testing & improve complex conversion ([#399](https://github.com/go-python/gopy/issues/399)) ([d39a31b](https://github.com/go-python/gopy/commit/d39a31b25439fe7c40370f9f28a24652c6fda372))
* Add gopy version command & release-please pipeline ([#402](https://github.com/go-python/gopy/issues/402)) ([cd45651](https://github.com/go-python/gopy/commit/cd456511c8489801b34387a20d10f36472bcc329))


### Build System

* Append existing CFLAGS and LDFLAGS for CGO ([fc6df6c](https://github.com/go-python/gopy/commit/fc6df6c56ef1f1e4e36f4f936d287e13843c430c))
* Append existing CFLAGS and LDFLAGS for CGO ([d709cba](https://github.com/go-python/gopy/commit/d709cba2c1014cac6fefeab17f02daef60ead761))
