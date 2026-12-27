# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [1.0] - 2026-12-27

[1.0]: https://github.com/ccache/ccache-storage-redis/releases/tag/v1.0

### Added

- New `password-env` and `password-file` attributes for reading passwords from
  environment variables and files.
- Redis Cluster support via `@cluster=true`, with repeatable `@cluster-seed`
  attributes for additional discovery endpoints.

### Changed

- Replace miniredis with Redis or Valkey server processes in tests to simplify
  packaging for Linux distributions.

### Security

- Rebuild binary releases with Go 1.27.5.

## [0.2.1] - 2026-10-27

[0.2.1]: https://github.com/ccache/ccache-storage-http-go/releases/tag/v0.2.1

### Security

- Rebuild binary releases with Go 1.26.10.

## [0.2] - 2026-09-13

[0.2]: https://github.com/ccache/ccache-storage-redis/releases/tag/v0.2

### Added

- Prebuilt linux-s390x binary release.
- New `connection-pool-size` attribute for setting the maximum number of
  connections.

## [0.1] - 2026-07-29

[0.1]: https://github.com/ccache/ccache-storage-redis/releases/tag/v0.1

### Added

- Implemented first version.
