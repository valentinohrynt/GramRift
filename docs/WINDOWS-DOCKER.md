# Windows Docker Desktop deployment (bridge network + remote browser)

This guide covers the Windows-specific GramRift deployment in `compose.windows.yaml`. It uses an ordinary Docker bridge network and explicit loopback-only host port publishing, because Docker Desktop on Windows does not use Linux `network_mode: host` the same way as a Linux host.

The existing Linux host-network deployments (`compose.yaml`, `compose.remote.yaml`, `compose.https.yaml`) are separate and are not changed by this guide. Native Windows and Linux execution continues to require loopback listeners.

## Prerequisites

- Windows 10/11 with Docker Desktop using Linux containers (WSL2 backend recommended).
- Docker Engine and Docker Compose plugin available in PowerShell (`docker version`, `docker compose version`).
- Ports `18743` and `18745` free on `127.0.0.1`.
- PowerShell and the repository checkout at the project root.
- Enough Docker Desktop memory/disk for Chromium (the deployment allocates 512 MiB `/dev/shm`).

Do not change Docker Desktop to host networking and do not publish GOWA or GramRift beyond loopback. No port `80`, `443`, `18746`, LAN listener, reverse proxy, or public tunnel is used.

## Architecture

`compose.windows.yaml` builds the existing Dockerfile `browser` target locally as image `gramrift-windows:local` and runs one container in an isolated bridge network (`gramrift-windows_default`) with project name `gramrift-windows`:

```text
Windows host
  http://127.0.0.1:18743  -> published 127.0.0.1:18743 -> GramRift gateway + dashboard + REST API
  http://127.0.0.1:18745  -> published 127.0.0.1:18745 -> noVNC / websockify
                                                            |
                                                            v
                                                     x11vnc 127.0.0.1:18746 (unpublished)
                                                            |
                                                     Xvfb + Chromium
```

Inside the container:

- GramRift runs as non-root user `gramrift` (UID `10001`).
- `GRAMRIFT_CONTAINER_MODE=true` allows the gateway to bind `0.0.0.0:18743` **only inside this isolated container**. Native execution still rejects `0.0.0.0` and requires loopback.
- `GRAMRIFT_REMOTE_BROWSER_BIND=0.0.0.0` allows websockify to listen on the container interface. `x11vnc` remains bound to `127.0.0.1:18746` with RFB authentication, Xvfb keeps `-nolisten tcp`, and Chromium sandboxing is not disabled.
- `127.0.0.1:18743` and `127.0.0.1:18745` are the only published host ports. Port `18746` is never published.
- Docker Desktop's default seccomp profile blocks the unprivileged user-namespace creation used by Chromium's namespace sandbox, so the Compose file keeps Chromium sandboxing enabled and uses `seccomp=unconfined` together with `cap_drop: ALL`, `no-new-privileges:true`, non-root `gramrift`, and no privileged mode or Docker socket mount. Chromium is never launched with `--no-sandbox`.
- Basic Auth is mandatory for protected dashboard/API routes. HMAC verification, request validation, cross-origin mutation checks, and permitted-host checks remain enabled.
- No Docker socket is mounted, the container is not privileged, and GramRift is not run as root.

A health check in the image (`curl -fsS http://127.0.0.1:18743/health`) reports process health only. A healthy process does **not** prove an Instagram session is saved, connected, or that the inbox has been validated; those states are shown separately in the dashboard and in `scripts/windows-status.ps1`.

## Initial setup

From the repository root in PowerShell:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-setup.ps1
```

The script:

1. Verifies Docker Desktop is running with Linux containers and Docker Compose is available.
2. Creates the isolated private data directory `data-windows-docker/` (separate from native `data/`).
3. Generates a strong random Basic Auth password (32 random bytes, 64 hex characters) and a separate 8-character cryptographically random VNC password.
4. Creates `.env` with restricted Windows ACLs and never prints either secret.
5. Preserves an existing `.env` without overwriting credentials and validates required keys without displaying values.
6. Validates `compose.windows.yaml` with `docker compose config --quiet`.

`.env` is ignored by Git and must never be committed or shared. Read the dashboard username/password and VNC password from the local `.env` when you need to sign in; do not paste them into logs, reports, or chats.

## Start, stop, restart, logs, and status

Use the scripts, which always target `compose.windows.yaml` and project `gramrift-windows`:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-up.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-down.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-restart.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-logs.ps1 -Tail 100
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-status.ps1
```

- `windows-up.ps1` validates `.env`, builds the `browser` target locally, recreates only the GramRift Windows service, waits for container health, verifies authenticated dashboard availability and noVNC, and prints local URLs without credentials.
- `windows-down.ps1` stops the service gracefully without deleting the container, volume, or persistent data.
- `windows-restart.ps1` restarts only GramRift and verifies readiness.
- `windows-logs.ps1` follows logs and supports a bounded `-Tail` (1–10000); use `-NoFollow` for a snapshot. Logs may contain operational paths/events; do not share secrets or session data.
- `windows-status.ps1` reports container state, image ID, health, restart count, uptime, persistent mount, published ports, and separates process health from Instagram session saved/connected/inbox-validated state.

Direct Compose equivalents, if needed, are:

```powershell
docker compose --project-name gramrift-windows --file compose.windows.yaml --project-directory . up -d --no-build --force-recreate gramrift
docker compose --project-name gramrift-windows --file compose.windows.yaml --project-directory . stop gramrift
docker compose --project-name gramrift-windows --file compose.windows.yaml --project-directory . restart gramrift
docker compose --project-name gramrift-windows --file compose.windows.yaml --project-directory . logs --tail 100 --follow gramrift
```

## Dashboard and remote browser login

- Dashboard/REST API: [http://127.0.0.1:18743](http://127.0.0.1:18743) (HTTP Basic Auth from `.env`).
- noVNC remote browser: [http://127.0.0.1:18745/vnc.html](http://127.0.0.1:18745/vnc.html) (separate VNC password from `.env`).

To connect an Instagram account:

1. Open the dashboard and click **Connect Instagram** (or `POST /app/login` through the dashboard flow).
2. Open the noVNC page and enter the VNC password.
3. Complete Instagram login, two-factor verification, and any security challenge manually in the remote browser.
4. Wait for the dashboard to report `CONNECTED`.

GramRift does not automate credential entry or security challenges. The session and browser profile are written into `/app/data` (the persistent `data-windows-docker/` directory). One noVNC display is shared; connect one profile at a time. Closing noVNC does not stop the gateway.

## Persistent storage and session preservation

- Host persistent data: `data-windows-docker/` (ignored by Git and Docker build context).
- Container path: `/app/data`.
- Stored there: SQLite journals (`gateway.db` and WAL/SHM), encrypted Instagram session (`session.enc`), local key (`session.key`), Chromium browser profile, settings, webhook signing secrets, account profiles, API keys/operators, Autopilot state, and local snapshots.
- This deployment is isolated from native `data/`. Do not run another GramRift instance against `data-windows-docker/`.
- Data survives container restart, container recreation, image rebuild, Docker Desktop restart, and Windows restart. Container recreation is used during updates while the bind-mounted host directory remains intact.

The repository deliberately does **not** copy an existing native `data/` session into `data-windows-docker/`. Native and Docker deployments may have different Chromium/OS bindings, and reusing a session can fail or cause conflicts. If you intentionally migrate later, stop both processes, create an encrypted backup of both directories, keep the original `data/` untouched, copy only into a new test directory first, then start the Docker deployment and validate the session. Never overwrite the original or treat migration as guaranteed.

Recovery from startup problems:

1. Run `scripts\windows-status.ps1` and `scripts\windows-logs.ps1 -Tail 150`.
2. Confirm Docker Desktop is running Linux containers and `.env` has both required keys.
3. If `settings.json` is invalid, stop GramRift, preserve the data directory, move only `settings.json` aside with ACLs, and restart with safe bootstrap values; do not delete session/database files.
4. If the data directory lock is held, stop any other GramRift process using the same directory.
5. A healthy container after restart still requires checking Instagram session/connection/inbox state separately.

## Backup and restore

### Backup

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-backup.ps1
```

- Stops only the GramRift Windows service cleanly before copying, so SQLite databases and WAL/SHM files are consistent.
- Captures the complete `data-windows-docker/` directory and deployment configuration (`compose.windows.yaml`, `.env.example`, restore notes).
- If GPG is already installed, prompts interactively for a passphrase (never accepts it in arguments or logs), encrypts with GPG symmetric AES-256 using stdin, verifies by decrypting and comparing hashes, and removes temporary plaintext.
- If GPG is not installed, creates a clearly labeled **unencrypted `.tar`** archive in `backups/` and warns that it is not encrypted; it never labels an unencrypted file as encrypted. Install GPG separately if encrypted backups are required.
- Restarts GramRift in a `finally` path if it was running before the backup.
- `.env` credentials are intentionally not placed in the data archive; preserve them separately in a secure location. The live `.env` remains in the repository root with restricted ACLs.

### Restore

Restore only into a new staging directory first:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-restore.ps1 `
  -ArchivePath D:\path\to\gramrift-windows-YYYYMMDD-HHMMSS.tar `
  -StagingDirectory D:\path\to\new-staging-directory
```

The restore script:

1. Decrypts `.gpg` with an interactive passphrase (via stdin; never logged) or accepts a clearly labeled unencrypted `.tar`.
2. Verifies archive structure, rejects traversal/symlinks/unexpected members, checks required contents, extracts into a new staging directory with restricted ACLs, verifies every `manifest.sha256` hash, and runs SQLite `PRAGMA integrity_check` when Python is available.
3. Never changes the live data directory or starts the service in staging mode.

After reviewing the staged data (and webhook destinations/pending deliveries for replay implications), switch safely:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-restore.ps1 `
  -ArchivePath D:\path\to\archive.tar `
  -StagingDirectory D:\path\to\new-staging-directory-2 `
  -Activate
```

Activation requires the service to be stopped, moves the existing `data-windows-docker/` aside to `data-windows-docker.before-restore-<timestamp>` (preserved, not deleted), copies the verified staged data into place, and leaves the container **stopped**. It does not automatically start a restored gateway, because restored webhook queues may replay old deliveries. Review destinations and queues, then start with `scripts\windows-up.ps1` and independently verify restored operation before deleting the preserved original directory.

Do not copy active SQLite databases as a backup. If a startup/restore fails, keep both the old data directory and the verified archive; do not overwrite live data.

## Updating without losing the session

1. Create a backup first: `scripts\windows-backup.ps1`.
2. Update the checkout on `main` (`git switch main` is unnecessary if already there; `git pull --ff-only origin main`).
3. Run `scripts\windows-up.ps1`. It builds the current checkout's `browser` target into the local image and recreates the container while retaining `./data-windows-docker:/app/data`.
4. Verify `scripts\windows-status.ps1` and dashboard login/session state. The saved encrypted session and browser profile live in the persistent data directory; an upstream-expired session may still require login again.

There is no automatic registry update or release-image publishing workflow. Do not assume a remote tag matches the current checkout.

## Windows and Linux separation

- **Linux host-network deployment:** `compose.yaml`, `compose.remote.yaml`, `compose.https.yaml`, `deploy/Caddyfile`, and `scripts/host-*.sh` are unchanged. Linux remote browser defaults to `GRAMRIFT_REMOTE_BROWSER_BIND=127.0.0.1`, appropriate with host networking/SSH tunnel.
- **Windows Docker deployment:** `compose.windows.yaml` is bridge-based and opts into `GRAMRIFT_CONTAINER_MODE=true` and `GRAMRIFT_REMOTE_BROWSER_BIND=0.0.0.0` internally. Host ports are explicitly published on `127.0.0.1` only.

Do not combine the Windows Compose file with `compose.https.yaml` or expose it through a tunnel without a separate authorized design.
