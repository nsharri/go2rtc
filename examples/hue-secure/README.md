# Hue Secure development foundation (PR 1)

This is an isolated go2rtc development deployment for investigating Hue Secure
CMW001 HomeKit ingestion into Scrypted. It does not implement Hue pairing or
provide HKSV by itself. A supported pairing credential or authorization mechanism
is still required. Do not guess setup codes or remove a working Apple Home pairing
to test this baseline.

## Roadmap

1. Development environment, CI and Docker builds (this change).
2. Sanitized HomeKit discovery and pairing diagnostics.
3. Hue-specific authorized pairing compatibility (feasibility milestone).
4. Video and audio compatibility.
5. Motion events.
6. Stream recovery and reliability testing.
7. User documentation and upstream contribution.

Keep these as separate PRs. PRs 4–6 depend on successfully authorizing a stream.

## Baseline and local checks

The starting fork revision is `41e43dc4ee052b7dcb8e520ecc13846ee7326ad5`.
The previously installed revision was `e220416fd477324be6d4e85491b1b2903a8bf4ee`;
these are different revisions, so record the development revision with every test.
To inspect the changes between them:

```sh
git diff --stat e220416fd477324be6d4e85491b1b2903a8bf4ee 41e43dc4ee052b7dcb8e520ecc13846ee7326ad5
```

Use the Go version from `go.mod` or newer (the Docker build uses Go 1.27):

```sh
go test ./... -timeout 15s
go vet ./...
make build
./go2rtc -version
docker build -f docker/Dockerfile -t go2rtc:hue-dev .
```

The existing Go workflow tests PRs and pushes to `feature/hue-*` branches. The existing
build workflow now builds and smoke-tests PR images without registry login or
publication. Pushes to `feature/hue-*` branches also publish development images
to GHCR using `GITHUB_TOKEN` with `packages: write`; no personal token or DockerHub
secret is needed in the fork. Enable Actions and package creation in the fork if
organization policy requires it. Use the full image's `hue-<short-sha>` tag from
the workflow output, or its digest, for repeatable deployment. Avoid `latest`.

## Isolated Unraid deployment

Run these commands on Unraid from a checkout of this branch, after a successful
image build. This directory uses host networking for local mDNS discovery.
Confirm ports 1986, 8556 and 8444 are free before starting. The existing
`go2rtc-hue` container and its appdata directory must remain separate.

```sh
mkdir -p /mnt/user/appdata/go2rtc-hue-dev
chmod 700 /mnt/user/appdata/go2rtc-hue-dev
# First setup only: do not overwrite an existing development configuration.
test -e /mnt/user/appdata/go2rtc-hue-dev/go2rtc.yaml || cp examples/hue-secure/go2rtc.yaml /mnt/user/appdata/go2rtc-hue-dev/go2rtc.yaml
chmod 600 /mnt/user/appdata/go2rtc-hue-dev/go2rtc.yaml
export HUE_DEV_IMAGE=ghcr.io/nsharri/go2rtc:hue-REPLACE_WITH_BUILD_SHA
docker compose -f examples/hue-secure/compose.yaml config
docker compose -f examples/hue-secure/compose.yaml pull
docker compose -f examples/hue-secure/compose.yaml up -d
curl --fail http://127.0.0.1:1986/api
docker exec go2rtc-hue-dev go2rtc -version
```

If GHCR reports unauthorized, grant the pulling account read access to the package
and authenticate on Unraid with a read-only package credential. Keep credentials
out of Compose and source control.

The API and RTSP endpoints bind to the Unraid host's loopback interface. Scrypted
can reach `rtsp://127.0.0.1:8556/<stream>` only when it shares that host network;
other container networks need a separately reviewed access configuration. For UI
access from your computer, use an SSH tunnel to Unraid:

```sh
ssh -L 1986:127.0.0.1:1986 YOUR_UNRAID_SSH_USER@YOUR_UNRAID_HOST
```

Then open `http://127.0.0.1:1986`. Verify `/api` reports the intended revision,
check that the existing service still works, and test discovery using
`/api/discovery/homekit`. Discovery alone does not establish pairing support.
The baseline SRTP address is also loopback-only; camera media testing in PR 4
will require a reachable SRTP address and a review of the existing VLAN rules.
Do not enable debug logging or share raw configuration: later HomeKit stream URLs
contain pairing keys. Keep configuration backups private and outside Git.
No firewall or camera encryption changes are required by this foundation.

## Rollback

```sh
docker compose -f examples/hue-secure/compose.yaml down
```

This stops only the development deployment and preserves its bind-mounted config.
The original container remains available. To return to an earlier development
image, set `HUE_DEV_IMAGE` to the previously recorded tag/digest and run `up -d`.
Back up the private development config before future pairing experiments.

## Pairing diagnostics (PR 2)

From the Unraid host or the existing SSH tunnel:

```sh
curl --fail 'http://127.0.0.1:1986/api/discovery/homekit?diagnostics=1'
```

This read-only report performs mDNS discovery; it does not connect to the camera,
try a PIN, alter pairing, or read stored stream credentials. Each camera/doorbell
report includes model, protocol, category, raw feature/status flags, and decoded
`unpaired`, `hardware_authentication`, and `software_authentication` bits. Missing
or invalid flags produce `null`, not a guessed capability. An empty array means
no complete camera/doorbell advertisement was discovered during this scan.
The report omits accessory names, addresses, device IDs, and setup hashes.
Model and protocol strings still come from the accessory; review them before
sharing. The normal discovery response remains unchanged and contains identifiers.

`unpaired` means the accessory advertises that it has no paired controllers.
Authentication flags describe advertised HAP features; they do not reveal a setup
code or prove that Hue manufacturer-assisted pairing is supported by go2rtc.

When using the existing pairing UI with a legitimate setup code, rejected HAP
pair-setup responses identify the response stage (M2, M4 or M6) and numeric HAP
error code. Unexpected state errors include only state numbers. PIN validation
errors no longer echo the submitted PIN, and protocol errors no longer dump
keys, proofs or encrypted payloads. Error 2 means setup-code or signature
verification failed; it does not prove which one failed. Respect device retry
limits; this change does not retry or automate pairing attempts.

These changes sanitize pairing errors and the opt-in discovery report, not every
existing go2rtc endpoint or trace log. Continue keeping raw configuration, URLs,
and debug logs private. Hardware validation is still required before claiming
Hue pairing or media compatibility.
