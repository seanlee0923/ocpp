# Testing

[한국어](../testing.md) | **English**

## Interoperability with other implementations

Testing an implementation only against itself lets both ends share the same
misreading, so the library has been connected to OCPP implementations written by
others. Results as of 2026-12-11, with the `v0.8.0` code.

| Peer | Kind | Version |
|---|---|---|
| [SteVe](https://github.com/steve-community/steve) | CSMS | 3.15.0 |
| [CitrineOS](https://github.com/citrineos/citrineos-core) | CSMS | 2.1.0 |
| [EVerest](https://github.com/EVerest/everest-demo) | Charging station | 2025.10.0 |

### `station` (charging station client)

| Peer | OCPP | What was checked | Result |
|---|---|---|---|
| CitrineOS | 2.1 | Basic Auth, station→CSMS messages and a transaction, CSMS→station requests, keepalive, reconnect, stop | 61/61 |
| CitrineOS | 2.0.1 | Same | 60/60 |
| CitrineOS | 1.6 | Same | 35/38 ¹ |
| CitrineOS | 1.6, 2.0.1, 2.1 | Security Profiles 2 and 3, and refusal of a wrong password, an untrusted server, a missing client certificate and another station's certificate | Passed |
| SteVe | 1.6 | Core and remote operations, keepalive, reconnect | Passed |
| SteVe | 1.6 | The 11 Security Whitepaper messages, from sending a CSR to receiving the signed certificate | Passed |

¹ CitrineOS does not implement the other three on 1.6
(`LogStatusNotification`, `SignedFirmwareStatusNotification`,
`SignedUpdateFirmware`). The same messages pass against SteVe.

### `csms` (server)

| Peer | OCPP | What was checked | Result |
|---|---|---|---|
| EVerest | 2.1 | `profiles/ocpp21`, CSMS→station requests, a transaction from remote start to stop | Passed |
| EVerest | 2.0.1 | Same, and reconnection after a CSMS restart | Passed |
| EVerest | 1.6 | `profiles/ocpp16`, requests and a transaction, Security Whitepaper messages | Passed |
| EVerest | 1.6 | Security Profile 2 → certificate issuance → Security Profile 3 with that certificate | Passed |

### Not covered

- Most features new in OCPP 2.1 (DER control, periodic event streams, battery
  swap and so on): none of the peers supports them.
- `csms` over TLS with OCPP 2.x was not checked against an external station
  (only with 1.6).
- Physical charging station hardware.
- No official OCA certification (OCTT).

## Running the tests

```sh
GOCACHE=/tmp/ocpp-build-cache go vet ./...
GOCACHE=/tmp/ocpp-build-cache go test ./...
GOCACHE=/tmp/ocpp-build-cache go test -race ./...
golangci-lint run ./...
```

WebSocket integration tests use a local loopback port.

Real, cross-package execution coverage (including the generated types) is
measured with the following. As of 2026-07-19 it's 66.5%; hand-written core
packages such as `csms`/`internal` are individually in the 80%s. The 387
generated types (`v16`/`v201`/`v21`, marked `DO NOT EDIT`) and `examples/`
have essentially no branching logic or aren't meant to be tested, which drags
the local number down, so the Codecov badge reports a number computed with
those paths excluded via `codecov.yml`.

```sh
GOCACHE=/tmp/ocpp-build-cache go test -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | tail -1
```

The regular suite includes a bounded load test that processes 800 CALLs
across 16 sessions, and a concurrent outbound pending-call limit test. It
also includes regression tests confirming that sessions, pending calls, the
read loop, profile state, and goroutines are released after repeated
abrupt disconnects. Long-running soak tests are opt-in and log heap/goroutine
statistics before and after the run.

```sh
OCPP_SOAK_DURATION=30m GOCACHE=/tmp/ocpp-build-cache go test -race \
  -timeout 35m -run '^TestSessionSoak$' ./csms
```

`go test`'s default `-timeout` is 10 minutes, so you must pass a `-timeout`
longer than `OCPP_SOAK_DURATION`.

## Benchmarks

Benchmarks cover frame encode/decode, schema validation, Router dispatch, and
a full WebSocket loopback round trip.

```sh
GOCACHE=/tmp/ocpp-build-cache go test -run '^$' -bench . -benchmem ./...
```

Reference numbers below (Apple M2, median of `-benchtime=1s -count=3`;
actual results vary with hardware and system load).

| Benchmark | Time/op | Bytes/op | Allocs/op |
|---|---:|---:|---:|
| `DecodeCall` | 5.85 µs | 4.8 KB | 115 |
| `EncodeCallResult` | 1.55 µs | 969 B | 21 |
| `ValidateJSONSmall` (BootNotification) | 1.37 µs | 1.8 KB | 27 |
| `ValidateJSONLarge` (100-item array) | 57.0 µs | 55.6 KB | 1026 |
| `ValidateThenUnmarshalSmall` | 2.41 µs | 2.2 KB | 37 |
| `ValidateThenUnmarshalLarge` | 95.1 µs | 65.9 KB | 1143 |
| `RouterLookup`, 0 middleware | 16.1 ns | 0 B | 0 |
| `RouterLookup`, 5 middleware | 122.2 ns | 128 B | 6 |
| `InboundCallRoundTrip` (full WebSocket loopback round trip) | 30.8 µs | 6.0 KB | 86 |
| `InboundCallRoundTrip`, with `Config.Metrics` set (~0%, within measurement noise) | 30.8 µs | 6.0 KB | 86 |
| `OutboundCallRoundTrip` (`csms.Call` full round trip) | 35.4 µs | 12.9 KB | 202 |
| `OutboundCallRoundTrip`, with `Config.Metrics` set (+2.9%) | 36.5 µs | 12.9 KB | 202 |

Even a full round trip over a real network stays in the tens of
microseconds, so throughput is unlikely to be a bottleneck for OCPP, where a
single Charging Station sends a message every few minutes at most. For
deployments where many sessions send large-array payloads (such as
`NotifyPeriodicEventStream`) concurrently, see the
`ValidateJSONLarge`/`ValidateThenUnmarshalLarge` numbers.

Configuring `Config.Metrics` dispatches events through a fixed worker pool.
In the same-run comparison above, the inbound CALL difference was within
measurement noise, while outbound `csms.Call` increased by about 2.9%; the
allocation count was unchanged on both paths. Actual cost depends on the
`Metrics.Record` implementation. Leaving `Config.Metrics` unset avoids the
dispatch cost.
