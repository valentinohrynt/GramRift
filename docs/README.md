# Documentation

Start with [installation and quick start](../README.md#quick-start), the [Dashboard guide](DASHBOARD.md), or the [REST API and webhook reference](API.md). Additional guides cover [Configuration](CONFIGURATION.md), [Doctor](DOCTOR.md), [Troubleshooting](TROUBLESHOOTING.md), [Host maintenance](HOST-MAINTENANCE.md), [Windows Docker Desktop](WINDOWS-DOCKER.md), [Repair Center](REPAIR-GUIDE.md), [Protocol maintenance](PROTOCOL.md), [Autopilot](AUTOPILOT.md) and [Live acceptance](LIVE-ACCEPTANCE.md).

## Building and publishing documentation

The repository includes a static documentation generator but no GitHub Actions workflow. Building and publishing are manual. From the repository root, use Python 3.12 and Markdown 3.7:

```bash
python -m pip install markdown==3.7
python scripts/build-docs.py
python -m http.server 8080 --directory _site
```

Then open `http://127.0.0.1:8080/`. The generator reads the root `README.md`, `THIRD_PARTY_NOTICES.md` and every Markdown file under `docs/` (18 sources in the current tree), fails if a guide is missing from its manifest, and writes the complete manual, individual article pages, `sitemap.xml`, `robots.txt`, and copied theme assets to `_site/`.

Optional environment variables:

- `SITE_URL` sets the canonical base URL for metadata, links and the sitemap. It defaults to `https://valentinohrynt.github.io/GramRift`.
- `GITHUB_SHA` sets the revision used in source links and asset cache-busting names. It defaults to `main`.

Publishing is a separate manual deployment: build `_site/` from the revision you want to release, review it, and deploy that directory through your chosen static host or Pages process. The former automatic Pages workflow was removed, so repository changes alone do not redeploy an existing site. Python and Markdown are documentation-only dependencies; GramRift's Go runtime does not depend on them.

## Factory reset (all local profiles)

Settings → Danger zone → Factory reset. Type `RESET ALL` to confirm. The authenticated admin request durably schedules the reset and stops GramRift. Start the process again using the same GRAMRIFT_DATA directory to finish the reset before databases, browser sessions and workers open. A data-directory lock prevents two updated instances using the same data directory concurrently. A failed or incomplete reset blocks startup and keeps its marker so cleanup can be retried safely. All known GramRift-managed data and saved settings in that directory are removed, including profiles, session files, browser profile, local databases and backups, API keys, Doctor keys, captures, adaptive overrides and publication/delete journals. The requesting dashboard clears its GramRift browser storage. Deployment environment variables and .env, source code, unrelated files and external backups remain untouched. Instagram itself is not modified. Authentication, port and webhook defaults on restart are supplied by deployment configuration; other browser clients may need to clear their own local site data. Stop any older GramRift instance before updating; older builds do not honor the new lock.
