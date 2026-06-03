# attestation-server

Tiny HTTP wrapper around `AttestationClient`. Single static Linux binary,
no runtime deps.

## API

- `GET /` — embedded HTML UI that calls `/api/attest` and displays the
  decoded JWT claims.
- `GET /api/attest[?endpoint=<url>]` — runs
  `AttestationClient -o token -a <endpoint>` and returns its stdout. JSON
  output is passed through; raw output (e.g. a JWT) is wrapped as
  `{"token":"…"}`. Errors are `{"error":"…"}` with status `400`/`502`/`504`.
- `GET /healthz` — `ok`.

## Build

```powershell
pwsh ./build.ps1
```

Or directly:

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o attestation-server .
```

`build.ps1` produces an `out/` directory whose layout mirrors the target
filesystem:

```
out/
├── usr/local/bin/attestation-server
├── etc/systemd/system/attestation-server.service
└── etc/systemd/system-generators/attestation-server-generator   (autostart)
```

## Flags

| Flag | Default |
|---|---|
| `-addr` | `:8080` |
| `-client` | `/usr/local/bin/AttestationClient` |
| `-default-endpoint` | `https://london756061b9e01d4ff3.weu.attest.azure.net` |
| `-timeout` | `30s` |

## Install (mounted rootfs)

With the image rootfs mounted at `$ROOT`:

```bash
cp -a out/. "$ROOT/"
cp /path/to/AttestationClient "$ROOT/usr/local/bin/AttestationClient"
chmod 0755 "$ROOT/usr/local/bin/attestation-server" \
           "$ROOT/usr/local/bin/AttestationClient" \
           "$ROOT/etc/systemd/system-generators/attestation-server-generator"
```

Unmount and boot — `attestation-server.service` starts automatically.

The generator at `/etc/systemd/system-generators/attestation-server-generator`
runs early on every boot and creates the `multi-user.target.wants/`
symlink in systemd's runtime dir. This replaces the usual
`systemctl enable` step and works from a plain file copy (no need to
create a persistent symlink in the image).

Verify:

```bash
curl http://<vm-ip>:8080/healthz
curl http://<vm-ip>:8080/api/attest
```

## Notes

- `AttestationClient` needs `/dev/tpm0`/`/dev/tpmrm0`; the unit runs as
  `root`. To drop privileges, set `User=` and add the user to the `tss`
  group.
- The `endpoint` query param is validated as `http`/`https` and passed as a
  separate argv element — no shell, so no injection risk.
- No auth on the API; firewall the port or front it with a reverse proxy
  if it's externally reachable.
