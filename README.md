# ccache-storage-redis

A [ccache remote storage helper](https://ccache.dev/storage-helpers.html) for
Redis.

## Overview

This is a storage helper for [ccache] that enables caching compilation results
on Redis servers. It implements the [ccache remote storage helper protocol].

[ccache]: https://ccache.dev
[ccache remote storage helper protocol]: https://github.com/ccache/ccache/blob/master/doc/remote_storage_helper_spec.md

## Features

- Supports the Redis protocol over unencrypted or TLS/SSL network connections,
  as well as over unencrypted over local Unix domain socket connections
- Cross-platform: Linux, macOS, Windows
- Optional debug logging


## Installation

The helper should be installed in a [location where ccache searches for helper
programs]. Install it as:

- `ccache-storage-redis` for unencrypted Redis
- `ccache-storage-rediss` for Redis TLS/SSL
- `ccache-storage-redis+unix` for Redis on local Unix domain socket

[location where ccache searches for helper programs]: https://github.com/ccache/ccache/blob/master/doc/manual.adoc#storage-helper-process

### URL formats

| Transport          | Without a password attribute                                             | With `@password-env` or `@password-file`                      |
|--------------------|--------------------------------------------------------------------------|---------------------------------------------------------------|
| Unencrypted        | `redis://[[USERNAME:]PASSWORD@]HOST[:PORT][/DBNUMBER]`                   | `redis://[USERNAME@]HOST[:PORT][/DBNUMBER]`                   |
| TLS/SSL-encrypted  | `rediss://[[USERNAME:]PASSWORD@]HOST[:PORT][/DBNUMBER]`                  | `rediss://[USERNAME@]HOST[:PORT][/DBNUMBER]`                  |
| Unix domain socket | `redis+unix://[[USERNAME:]PASSWORD@]localhost/SOCKET_PATH[?db=DBNUMBER]` | `redis+unix://[USERNAME@]localhost/SOCKET_PATH[?db=DBNUMBER]` |

For a Unix domain socket with the default Redis user, you can also use
`redis+unix:SOCKET_PATH[?db=DBNUMBER]`, with an optional password attribute.

### Using a prebuilt binary

Grab a prebuilt binary from
[Releases](https://github.com/ccache/ccache-storage-redis/releases) and place it
in a suitable directory as described above.

### Building from source

```bash
# Clone the repository:
git clone https://github.com/ccache/ccache-storage-redis
cd ccache-storage-redis

# On Windows:
go mod download
go build -ldflags="-s -w" -trimpath -o ccache-storage-redis.exe .

# On Linux/macOS and similar:
make

# Install ccache-storage-redis plus ccache-storage-rediss and
# ccache-storage-redis+unix symlinks in /usr/local/bin:
make install

# Install ccache-storage-redis  plus ccache-storage-rediss and
# ccache-storage-redis+unix symlinks in /example/dir:
make install INSTALL_DIR=/example/dir
```

## Configuration

The helper is configured via ccache's [`remote_storage` configuration]. The
binary is automatically invoked by ccache when needed.

For example:

```bash
# Set the CCACHE_REMOTE_STORAGE environment variable:
export CCACHE_REMOTE_STORAGE="redis://cache.example.com"

# Or set remote_storage in ccache's configuration file:
ccache -o remote_storage="redis://cache.example.com"
```

[`remote_storage` configuration]: https://github.com/ccache/ccache/blob/master/doc/manual.adoc#remote-storage-backends

See also the [Redis storage wiki page] for tips on how to set up a storage server.

[Redis storage wiki page]: https://github.com/ccache/ccache/wiki/Redis-storage

Example ccache configuration:

```
remote_storage = redis://cache.example.com
```

Or as an environment variable:

```bash
export CCACHE_REMOTE_STORAGE="redis://cache.example.com"
```

### Configuration attributes

The helper supports the following custom attributes:

- `@connection-pool-size`: Connection pool size. In cluster mode this applies
  per node. Defaults to [go-redis]'s default.
- `@password-env`: Name of an environment variable containing the password.
  Read once when the helper starts.
- `@password-file`: File containing the password. Read when authenticating each
  new connection, so passwords can be rotated without restarting the helper.
  Existing authenticated connections remain usable. Cannot be combined with
  `@password-env`. One trailing LF or CRLF is removed from the file contents.

Both attributes override a password in the URL. With either attribute, a username
in the URL is treated as a username instead of a legacy password-only URL.

Examples:

```bash
# Password from an environment variable
export CCACHE_REMOTE_STORAGE="redis://user@cache.example.com @password-env=CACHE_PASSWORD"

# Password from a file, using the default Redis user
export CCACHE_REMOTE_STORAGE="redis://cache.example.com @password-file=/path/to/password"
```

[go-redis]: https://github.com/redis/go-redis

### Redis Cluster

Add `@cluster` to enable cluster routing. The URL supplies the first seed
address and selects TCP (`redis://`) or TLS (`rediss://`). Add one
`@cluster-seed=host:port` attribute for each additional seed. Use brackets
around IPv6 addresses.

```ini
remote_storage = redis://cache.example.com:6379 @cluster
```

```ini
remote_storage = rediss://ccache@cache-1.example.com:6379 @cluster @cluster-seed=cache-2.example.com:6379 @cluster-seed=cache-3.example.com:6379 @password-file=/run/secrets/redis-password
```

The main URL supplies the username for the entire cluster. The helper uses that
username and the configured password for every node, including those it
discovers through the seed addresses. Make sure the helper can reach the
addresses advertised by the cluster and, if you use TLS, that those addresses
match the node certificates. Redis Cluster supports only database 0.

## Optional debug logging

You can set the `CRSH_LOGFILE` environment variable to enable debug logging to a
file:

```bash
export CRSH_LOGFILE=/path/to/debug.log
```

Note: The helper process is spawned by ccache, so the environment variable must
be set before ccache is invoked.

Warning: The debug log is not redacted and may contain secrets such as
credentials. Only enable it for troubleshooting and protect or delete the log
file afterwards.

## Contributing

Contributions are welcome! Please submit pull requests or open issues on GitHub.

### Running tests

Run `go test ./...` or `make test` to run the full test suite. Install
`redis-server` or `valkey-server` in `PATH`, or set `REDIS_SERVER` to the server
executable. Tests start and stop their own servers with persistence disabled.
Standalone tests use Unix sockets and cluster tests use loopback TCP. Tests
that require a server are skipped on Windows.

Use `go test -short ./...` to skip tests that require a server.
