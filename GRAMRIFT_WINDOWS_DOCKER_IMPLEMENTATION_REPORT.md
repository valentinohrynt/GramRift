# GramRift Windows Docker Desktop Implementation Report

Date: 2026-12-22

## 1. Final Classification

**A. WINDOWS DOCKER DEPLOYMENT IMPLEMENTED AND VERIFIED**

GramRift now builds and runs through a Windows-specific bridge-network Docker Compose deployment (`compose.windows.yaml`), with loopback-only dashboard and noVNC access, non-root runtime, VNC authentication, persistent `data-windows-docker/` storage, secure setup/operations/backup/restore scripts, and verified persistence across restart, rebuild, and container recreation. The Linux host-network Compose files remain unchanged and validate successfully.

The deployment is running and ready for manual Instagram login. No Instagram login, account mutation, or message send was performed.

## 2. Windows and Docker Environment

| Item | Observed value |
| --- | --- |
| OS | Windows 11 Home Single Language, version 10.0.26300, build 26300 |
| Docker CLI / Engine | 29.10.1 / 29.10.1 |
| Docker Compose | v5.8.1 |
| Docker container OS | Linux (`OSType=linux`, `x86_64`) |
| Docker backend | Docker Desktop WSL2 (`Kernel 6.18.33.2-microsoft-standard-WSL2`) |
| WSL | Default distro Ubuntu, WSL version 2 |
| Docker resources | 16 CPUs, 15.28 GiB total memory |
| Available disk | Approximately 99.6 GB free on C:, 56.3 GB free on D: |
| Ports before start | 18743, 18745, and 18746 were free; 80/443 free |
| Existing containers | GOWA and packident containers left untouched; drift container left untouched |

Docker Desktop's default seccomp profile blocked unprivileged user-namespace creation required by Chromium's namespace sandbox. The Windows Compose deployment keeps Chromium sandboxing enabled and uses `seccomp=unconfined` together with `cap_drop: ALL`, `no-new-privileges:true`, non-root execution, and no privileged mode or Docker socket mount. Chromium is never run with `--no-sandbox`.

## 3. Local Repository Branch and HEAD

- Repository: `D:\chatbot\GramRift`
- Remote `origin`: `https://github.com/valentinohrynt/GramRift.git`
- Branch: `main`
- HEAD: `ed3210f6bd142439b63ff449eabd0c1de3e0dc6e` (unchanged; no commits, pushes, branch changes, resets, cleans, or stashes)
- Pre-existing native `data/` directory and native runtime were not modified or copied.

## 4. Deployment Architecture

- Compose file: `compose.windows.yaml`
- Project name: `gramrift-windows`
- Image: `gramrift-windows:local`, built locally from the existing `Dockerfile` `browser` target.
- Network: ordinary Docker bridge network `gramrift-windows_default` (no `network_mode: host`).
- Container runtime:
  - Entrypoint: `/usr/bin/tini -g -- /usr/local/bin/gramrift-remote`
  - Non-root user: `gramrift` (UID `10001`, GID `10001`)
  - GramRift gateway: `0.0.0.0:18743` inside the isolated container only, enabled by explicit `GRAMRIFT_CONTAINER_MODE=true`.
  - Dashboard, embedded UI, REST API, WebSocket event feed, SQLite journal, session manager, and Chromium profile all run in this container.
  - Xvfb: `:99 -screen 0 1365x900x24 -nolisten tcp` with Xauthority.
  - x11vnc: bound only to `127.0.0.1:18746`, with `-rfbauth` and temporary `0600` password file.
  - websockify/noVNC: `0.0.0.0:18745` inside the container (`GRAMRIFT_REMOTE_BROWSER_BIND=0.0.0.0`), published by Docker only on host `127.0.0.1:18745`.
- Host port publishing:
  - `127.0.0.1:18743 -> 18743/tcp`
  - `127.0.0.1:18745 -> 18745/tcp`
  - Internal VNC port `18746` is not published.
  - No port `80` or `443` is published by GramRift.
- Persistent bind mount: `D:\chatbot\GramRift\data-windows-docker -> /app/data`.
- Restart policy: `unless-stopped`.
- Log rotation: `json-file`, `max-size=10m`, `max-file=3`.
- Shared memory: `/dev/shm` 512 MiB for Chromium.
- Health check: `curl -fsS http://127.0.0.1:18743/health` (added `curl` and `chromium-sandbox` as minimal runtime dependencies).
- No Docker socket mount, no privileged mode, no added Linux capabilities, all capabilities dropped, and `no-new-privileges:true`.

## 5. New and Modified Files

### New files

- `compose.windows.yaml`
- `.gitattributes` (`*.sh text eol=lf` to keep shell scripts LF-safe)
- `docs/WINDOWS-DOCKER.md`
- `scripts/windows-common.ps1`
- `scripts/windows-setup.ps1`
- `scripts/windows-up.ps1`
- `scripts/windows-down.ps1`
- `scripts/windows-restart.ps1`
- `scripts/windows-logs.ps1`
- `scripts/windows-status.ps1`
- `scripts/windows-backup.ps1`
- `scripts/windows-restore.ps1`
- `cmd/gramrift/container_mode_test.go`
- `GRAMRIFT_WINDOWS_DOCKER_IMPLEMENTATION_REPORT.md` (this local report)

### Modified files

- `cmd/gramrift/config.go` — opt-in `GRAMRIFT_CONTAINER_MODE` listener validation; native loopback enforcement retained; container mode allows only loopback or `0.0.0.0`; invalid boolean/other external hosts fail closed.
- `cmd/gramrift/settings.go` — saved/dashboard settings use the same listener policy; arbitrary external hosts remain rejected.
- `deploy/remote-browser.sh` — optional `GRAMRIFT_REMOTE_BROWSER_BIND` (default `127.0.0.1`); validates only `127.0.0.1` or `0.0.0.0`; x11vnc remains loopback-only with RFB auth.
- `Dockerfile` — added `curl` to runtime and `chromium-sandbox` to browser stage; added `HEALTHCHECK`; normalized CRLF on the copied entrypoint script; preserved multi-stage build, non-root user, and Chromium setup.
- `.env.example` — documented Windows container-mode/remote-browser-bind variables without secrets.
- `.gitignore` — added `data-windows-docker/`, restore backup directories, `backups/`, and local tar patterns.
- `.dockerignore` — excluded `.env*`, Windows Docker data/restore dirs, backups, and runtime/binary/archive artifacts.
- `README.md` — added Windows Docker Desktop section and documentation link.
- `docs/README.md` — added Windows Docker guide to index and updated source count to 18.
- `docs/CONFIGURATION.md` — documented listener/container-mode/remote-browser-bind variables and isolated Windows data directory.
- `docs/HOST-MAINTENANCE.md` — clarified Linux host-network scope and Windows Docker pointer.
- `docs/TROUBLESHOOTING.md` — added Windows Docker operational checks.
- `scripts/build-docs.py` — added Windows Docker documentation manifest entry and description.

Existing Linux Compose files (`compose.yaml`, `compose.remote.yaml`, `compose.https.yaml`), `deploy/Caddyfile`, `scripts/host-backup.sh`, and `scripts/host-update.sh` were not modified.

## 6. Docker Image Build Evidence

- Local image: `gramrift-windows:local`
- Final image ID: `sha256:55eb1f5189358e9a367c5a0dc19731db1464c6c382ae7239361b340d249637a6`
- Builds performed with `docker compose -f compose.windows.yaml build` and via `scripts/windows-up.ps1` (`browser` target).
- During troubleshooting, the first build caught a Dockerfile `HEALTHCHECK` syntax error (fixed to shell-form `CMD`), and Chromium startup caught the missing `chromium-sandbox` package (added and rebuilt). Final build succeeded and includes all fixes.
- Docker build context was small (tens of KB) after `.dockerignore` updates; native `data/`, `.env`, and `data-windows-docker/` were excluded from the image.
- Final image check confirmed no `/app/.env` and no build stage in the runtime image.

## 7. Container Identity and State

- Container name: `gramrift-windows-gramrift-1`
- Final container ID: `31b06ea88770` (full: `31b06ea88770...` verified via Docker inspect)
- Running image ID matches local image: `sha256:55eb1f5189358e9a367c5a0dc19731db1464c6c382ae7239361b340d249637a6`
- State: `running`
- Health: `healthy`
- Restart count: `0`
- Started at: `2026-12-22T11:06:32.046504212Z`
- Restart policy: `unless-stopped`
- Container user: `gramrift` (UID 10001)

## 8. Host Port Bindings

Verified via `docker port` and `Get-NetTCPConnection`:

- `127.0.0.1:18743 -> 18743/tcp` (dashboard/REST API)
- `127.0.0.1:18745 -> 18745/tcp` (noVNC)
- No host listener on `18746`, `80`, or `443`.
- No `0.0.0.0` or LAN host listener for GramRift.
- Docker network `gramrift-windows_default` is a bridge network.

## 9. Dashboard and noVNC Health Results

- `GET http://127.0.0.1:18743/health`: HTTP `200`, body `{"status":"ok"}`.
- Unauthenticated `GET /` and `GET /app/status`: HTTP `401` with Basic Auth challenge.
- Authenticated `GET /app/status`: HTTP `200`, state `DISCONNECTED` (fresh deployment; no Instagram session configured).
- Authenticated `GET /app/diagnostics`: HTTP `200`;
  - `saved_session=false`
  - `session_validated=false`
  - `stream_connected=false`
  - `dm_api_ready=false`
  - `state=DISCONNECTED`
- Authenticated `GET /app/hosting`: `listen=0.0.0.0:18743`, `public_url=""`, `remote_browser=true`.
- `GET http://127.0.0.1:18745/vnc.html`: HTTP `200`, noVNC page served.
- Docker healthcheck reports `healthy`; the status script distinguishes process health from Instagram session/connection/inbox state.

## 10. Authentication Verification

- `.env` was generated locally with a random 64-hex-character Basic Auth password and a distinct 8-character cryptographically random VNC password. Values were never printed, logged, committed, or included in this report.
- Basic Auth is required: `/health` is unauthenticated; `/` and `/app/status` return `401` without credentials; authenticated requests with generated credentials return `200`.
- Cross-origin mutation test (`Origin: http://evil.example` with valid Basic Auth): HTTP `403`.
- Permitted-host validation rejects arbitrary hosts; `APP_PUBLIC_URL` is absent/empty and no public proxy trust is enabled.
- Raw VNC handshake inside the container: banner `RFB 003.008`, security types `[2]` only; VNC authentication required, no unauthenticated (`1`) security type offered.
- x11vnc password file was mode `0600` owned by `gramrift`; x11vnc is bound only to `127.0.0.1:18746`.
- Docker logs were checked against the generated secrets and auth-header patterns: no Basic password, VNC password, or `Authorization: Basic` was present.

## 11. Persistent Storage Verification

- Host directory: `D:\chatbot\GramRift\data-windows-docker` (ignored by Git and Docker build context; restricted Windows ACL to current user, SYSTEM, and Administrators).
- Docker mount: `D:\chatbot\GramRift\data-windows-docker -> /app/data` read-write.
- App-created files observed: `gateway.db`, `gateway.db-shm`, `gateway.db-wal`, `.gramrift.lock`, `audit.json`, `connection-alerts.json`, `profiles/`, `backups/`.
- `gateway.db` integrity check (`PRAGMA integrity_check`) returned `ok`.
- Non-root write/permission test as `gramrift` (UID 10001) succeeded for directories, SQLite file with WAL, browser-profile directories, `session.key`, and `session.enc`; test files were removed afterward.
- Existing native `data/` directory (including native `session.enc`, `session.key`, browser profile, and gateway database) was left untouched and was not copied into `data-windows-docker/`.

## 12. Non-Root Runtime Verification

- Process listing showed `tini`, `gramrift-remote`, `Xvfb`, `x11vnc`, `websockify`, `gramrift`, and wrapper `sleep` all running as `uid=10001(gramrift) gid=10001(gramrift)`.
- Container config user: `gramrift`.
- Docker inspect: `privileged=false`, `cap_drop=[ALL]`, no added capabilities, no Docker socket mount.
- Security options: `no-new-privileges:true`, `seccomp=unconfined` (documented rationale: Docker default seccomp blocks namespace creation needed by Chromium's sandbox; Chromium sandboxing itself remains enabled).
- `chrome-sandbox` binary is present with setuid mode `4755`; Chromium was never launched with `--no-sandbox`.

## 13. Browser/Chromium Startup Verification

- Chromium version: `Chromium 156.0.8078.159 built on Debian GNU/Linux 12 (bookworm)`.
- X server reachability as `gramrift` with container Xauthority: `xdpyinfo` succeeded.
- Chromium started under `DISPLAY=:99` with the actual container `XAUTHORITY`, non-headless about:blank, `--user-data-dir` temp, `--remote-debugging-port=0`:
  - Process remained alive (`chromium_process_alive=true`).
  - Created `184` profile files and `DevToolsActivePort`.
  - Sandbox error count `0`; namespace error count `0`.
  - Only benign DBus/system warnings were emitted.
- No Instagram login page was opened and no credentials were entered.
- noVNC serves `vnc.html` and VNC authentication is required, ready for manual login.

## 14. Container Restart and Recreation Results

- Created persistence marker inside `/app/data` (visible on host in `data-windows-docker/`).
- `scripts/windows-restart.ps1`: container remained the same container ID, health returned `healthy`, marker and data remained present.
- `scripts/windows-down.ps1`: container state became `exited`; marker and data remained; listeners `18743`/`18745` closed.
- `scripts/windows-up.ps1`: rebuilt image locally, force-recreated the container (new container ID), preserved marker and `gateway.db`, same `.env` credentials remained effective, health returned `healthy`, and dashboard/noVNC checks passed.
- Multiple rebuild/recreate cycles during troubleshooting (initial build → healthcheck fix → `chromium-sandbox` fix → seccomp security fix → final build) preserved `data-windows-docker/` and its SQLite data.
- Final deployment state is running and healthy.

## 15. Backup and Restore Verification

- GPG is not installed on this Windows machine (`gpg` not found). The encrypted GPG AES-256 path is implemented (interactive passphrase via `Read-Host -AsSecureString`, passed to GPG via stdin, never in arguments/logs/.env), but was not exercised end-to-end.
- Backup script tested default fallback behavior with an explicit `.tar` output:
  - Gracefully stopped GramRift, verified stopped state, copied `data-windows-docker` and deployment config, generated `manifest.sha256` and metadata, and restarted GramRift in `finally` path with health verification.
  - Archive `backups/windows-docker-verification.tar` was 152,064 bytes, clearly labeled **unencrypted** with an explicit warning; `manifest` and archive members (`data/`, `config/`, `manifest.sha256`, `metadata.txt`) were verified.
  - Explicit `.gpg` output request without GPG installed failed safely and created no misleading encrypted file.
- Restore staging tested:
  - `windows-restore.ps1 -ArchivePath ... -StagingDirectory ...` verified archive structure, rejected unsafe paths, extracted to a new ACL-restricted staging directory, verified all manifest hashes, ran SQLite integrity check (`ok`), and did not touch the live data directory or running service.
  - Report output: `9 files`, `databases=1`, `session_files_present=false`, live service unchanged.
- Restore activation tested:
  - Stopped GramRift safely, moved live data to `data-windows-docker.before-restore-<timestamp>` (original preserved), copied staged data, verified 5 live data file hashes, left container stopped and warned about reviewing webhook destinations/pending replay.
  - Manual `windows-up.ps1` start after activation returned healthy; restored persistence marker and `gateway.db` were present and `gateway.db` integrity was `ok`.
  - Test-only backup/staging/before-restore artifacts were removed after successful verification; live data remains intact with current app-created files only.

## 16. Linux Deployment Regression Results

- `docker compose -f compose.yaml config --quiet`: exit `0`.
- `docker compose -f compose.remote.yaml config --quiet`: exit `0` (tested with temporary dummy env values, not local secret values).
- `docker compose -f compose.remote.yaml -f compose.https.yaml config --quiet`: exit `0`.
- `bash -n` (WSL) for `deploy/remote-browser.sh`, `scripts/host-backup.sh`, `scripts/host-update.sh`: exit `0`.
- `git diff` for `compose.yaml`, `compose.remote.yaml`, `compose.https.yaml`, `deploy/Caddyfile`, `scripts/host-backup.sh`, `scripts/host-update.sh`: no changes.
- `deploy/remote-browser.sh` default remains `GRAMRIFT_REMOTE_BROWSER_BIND=127.0.0.1`; x11vnc remains `-localhost -listen 127.0.0.1 -rfbport 18746 -rfbauth ...`; Xvfb keeps `-nolisten tcp`.
- Native listener tests confirm native mode still rejects `0.0.0.0`; container mode is opt-in and only for the isolated Windows container.

## 17. Go Test/Vet/Build Results

- `go mod tidy`: exit `0`; `go.mod` and `go.sum` unchanged.
- `go vet ./...`: **passed** (exit `0`).
- `go test ./...`: **passed** all packages:
  - `cmd/autopilot-acceptance`, `cmd/gramrift`, `internal/autopilot`, `internal/gateway`, `internal/store`, `internal/webhook`, `pkg/instagram`.
- `go build ./cmd/gramrift`: **passed** (exit `0`).
- `node tests/dashboard.mjs`: `Dashboard parser and script syntax passed`.
- `go test -race ./...`: **could not run due environment limitation**:
  - Default `CGO_ENABLED=0` reports `go: -race requires cgo; enable cgo by setting CGO_ENABLED=1`.
  - With `CGO_ENABLED=1`, execution fails with `cgo: C compiler "gcc" not found: executable file not found in %PATH%`. No GCC/C compiler is installed on this Windows machine.
- `node tests/responsive.mjs`: not run because Playwright module is not installed (`require.resolve('playwright')` failed); no packages were installed.
- Documentation site generator: `python -m py_compile scripts/build-docs.py` passed; manifest matches `18` listed/expected docs; full `scripts/build-docs.py` build was not run because Python `markdown` package is not installed.
- All PowerShell scripts parsed successfully with the PowerShell parser.

## 18. Security Audit

- Published host ports: only `127.0.0.1:18743` and `127.0.0.1:18745`; internal `18746` unpublished; no `80`/`443`; no LAN/public listeners.
- Container: non-root UID `10001`; `privileged=False`; `cap_drop=ALL`; no added capabilities; `no-new-privileges:true`; no Docker socket mount; bridge network; no `network_mode: host`.
- Chromium sandbox preserved; `seccomp=unconfined` used only to allow user namespaces blocked by default Docker Desktop seccomp; `chromium-sandbox` installed; no `--no-sandbox`.
- VNC security: x11vnc loopback-only with RFB password file (0600); raw handshake offers VNC auth type `2` only; no unauthenticated access.
- Dashboard/API: Basic Auth enforced; `/health` only unauthenticated route; cross-origin mutation rejected (`403`); permitted-host checks remain active; no `APP_PUBLIC_URL` set.
- Secrets: `.env` generated locally with strong random Basic Auth (32 random bytes/64 hex) and separate 8-char VNC password; restricted Windows ACL; values never printed in script output/report; image does not contain `.env`; `.env`, `data-windows-docker/`, `backups/`, native `data/`, and runtime binaries are ignored by Git/Docker build context.
- Docker logs checked for secret values/auth header: none found.
- No public tunnel, reverse proxy, Cloudflare/ngrok, firewall change, or TLS ingress was created.

## 19. Confirmation That No Instagram Account Mutation Occurred

- No Instagram login was attempted; no username, password, two-factor code, or security challenge was entered.
- No Instagram profile, credential, session, follow, like, comment, post, story, or setting mutation was performed.
- Chromium test used only `about:blank` with a temporary `/tmp` profile, then was terminated and its temp profile removed.
- Deployment status remains `DISCONNECTED`; `saved_session=false`; `session_validated=false`; `stream_connected=false`; `dm_api_ready=false`.

## 20. Confirmation That No Instagram DM Was Sent

- No DM, media, comment, social, or outbound Instagram API request was made.
- No REST send endpoint was called.
- No existing native `data/` session was copied or used by the Docker deployment.

## 21. Remaining Limitations

1. **Manual Instagram login required:** `data-windows-docker/` is intentionally a fresh isolated data directory. Complete login manually at `http://127.0.0.1:18743` and `http://127.0.0.1:18745/vnc.html` before expecting a connected session.
2. **GPG unavailable:** encrypted backup path is implemented but not runtime-tested because `gpg` is not installed. Current fallback creates a clearly labeled unencrypted `.tar`; protect/remove such archives accordingly.
3. **Race testing unavailable:** `go test -race ./...` requires cgo/GCC, which is not installed on this Windows host. Normal `go test ./...` and `go vet ./...` pass.
4. **Playwright responsive test unavailable:** `tests/responsive.mjs` was not run because Playwright is not installed; no software was installed.
5. **Documentation site build unavailable:** Python Markdown package is not installed; manifest and syntax checks passed.
6. **No live Instagram acceptance:** Automated checks cover deployment/security/persistence, not Instagram login, inbox, delivery, or protocol acceptance against an authorized account.
7. **Windows bind-mount permissions:** Windows ACLs restrict host access; inside Docker Desktop the bind directory appears `drwxrwxrwx` with files created as `gramrift` UID 10001 and mode 600/700. Treat the Windows directory as sensitive private storage.

## 22. Exact Commands for Future Daily Operation

All commands run from `D:\chatbot\GramRift` in PowerShell:

```powershell
# First-time setup (or validate/reapply ACLs without replacing existing .env)
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-setup.ps1

# Build current browser image and start/recreate GramRift
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-up.ps1

# Status (container, image, health, uptime, mount, Instagram state separated)
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-status.ps1

# Stop gracefully without deleting data
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-down.ps1

# Restart without deleting data
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-restart.ps1

# Follow logs; bounded snapshot with -NoFollow
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-logs.ps1 -Tail 100
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-logs.ps1 -Tail 100 -NoFollow

# Backup (GPG AES-256 prompt when GPG is installed; unencrypted .tar fallback otherwise)
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-backup.ps1

# Restore into a separate staging directory first
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-restore.ps1 `
  -ArchivePath D:\path\to\gramrift-windows-YYYYMMDD-HHMMSS.tar `
  -StagingDirectory D:\path\to\new-staging-directory

# After reviewing staged data/webhooks, activate safely (service must stop; container stays stopped)
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\windows-restore.ps1 `
  -ArchivePath D:\path\to\archive.tar `
  -StagingDirectory D:\path\to\new-staging-directory-2 `
  -Activate
```

Dashboard: `http://127.0.0.1:18743`
noVNC remote browser: `http://127.0.0.1:18745/vnc.html`
Read credentials from the local `.env`; never paste them into reports, logs, or chats.

Update workflow: create backup, `git pull --ff-only origin main` (preserve existing branch), run `scripts\windows-up.ps1` (builds and recreates container while retaining `data-windows-docker/`), verify with `scripts\windows-status.ps1`.

## 23. Git Status and Change Inventory

- Branch: `main`
- HEAD: `ed3210f6bd142439b63ff449eabd0c1de3e0dc6e` (unchanged; no commit/push)
- Modified tracked files:
  - `.dockerignore`, `.env.example`, `.gitignore`, `Dockerfile`, `README.md`
  - `cmd/gramrift/config.go`, `cmd/gramrift/settings.go`
  - `deploy/remote-browser.sh`
  - `docs/CONFIGURATION.md`, `docs/HOST-MAINTENANCE.md`, `docs/README.md`, `docs/TROUBLESHOOTING.md`
  - `scripts/build-docs.py`
- New untracked project files:
  - `.gitattributes`, `compose.windows.yaml`, `cmd/gramrift/container_mode_test.go`
  - `docs/WINDOWS-DOCKER.md`
  - `scripts/windows-common.ps1`, `scripts/windows-setup.ps1`, `scripts/windows-up.ps1`, `scripts/windows-down.ps1`, `scripts/windows-restart.ps1`, `scripts/windows-logs.ps1`, `scripts/windows-status.ps1`, `scripts/windows-backup.ps1`, `scripts/windows-restore.ps1`
  - `GRAMRIFT_WINDOWS_DOCKER_IMPLEMENTATION_REPORT.md` (local report)
- Local-only ignored/untracked artifacts intentionally excluded from Git:
  - `.env` (generated credentials; restricted ACL)
  - `data-windows-docker/` (persistent private deployment data)
  - `backups/` (local backup directory; test artifacts cleaned)
  - native `data/` (existing native runtime data; untouched)
  - `gramrift.exe` (local build artifact; ignored)
- `git diff --check`: passed.
