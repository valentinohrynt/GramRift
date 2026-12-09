# Documentation

Start with [Dashboard guide](DASHBOARD.md) for every dashboard page, or use [REST API](API.md), [Configuration](CONFIGURATION.md), [Doctor](DOCTOR.md), [Troubleshooting](TROUBLESHOOTING.md), [Host maintenance](HOST-MAINTENANCE.md), [Protocol](PROTOCOL.md) and [Live acceptance](LIVE-ACCEPTANCE.md).

## Publishing GitHub Pages

In repository Settings → Pages, select GitHub Actions as the source. The Documentation Pages workflow builds the static site from Markdown on main and the development branch. It deploys automatically on main, or when manually dispatched on an authorized branch; the github-pages environment must permit that branch. The build artifact is available before deployment. If Pages is not enabled, enable it in repository settings first. The intended URL is https://valentinohrynt.github.io/GramRift/.

For local preview, use Python 3.12, install Markdown 3.7, run python scripts/build-docs.py from the repository, then python -m http.server 8080 --directory _site. This is a documentation-only build dependency; GramRift's Go runtime does not depend on Python or Markdown.
