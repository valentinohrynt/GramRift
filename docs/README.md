# Documentation

Start with [installation and quick start](../README.md#quick-start) or the [Dashboard guide](DASHBOARD.md) for every dashboard page, or use [REST API](API.md), [Configuration](CONFIGURATION.md), [Doctor](DOCTOR.md), [Troubleshooting](TROUBLESHOOTING.md), [Host maintenance](HOST-MAINTENANCE.md), [Protocol](PROTOCOL.md) and [Live acceptance](LIVE-ACCEPTANCE.md).

## Publishing GitHub Pages

In repository Settings → Pages, select GitHub Actions as the source. The Documentation Pages workflow builds the static site from the root README, third-party notices and every Markdown guide in docs/ on main and the development branch. The homepage is a complete single-page manual with anchored navigation. Individual article URLs remain available for direct links and search discovery. Changes to any source Markdown trigger the documentation build. It deploys automatically on main, or when manually dispatched on an authorized branch; the github-pages environment must permit that branch. The build artifact is available before deployment. If Pages is not enabled, enable it in repository settings first. The default project URL is https://valentinohrynt.github.io/GramRift/. The configured custom domain is used for canonical URLs and the sitemap when available.

For local preview, use Python 3.12, install Markdown 3.7, run python scripts/build-docs.py from the repository, then python -m http.server 8080 --directory _site. This is a documentation-only build dependency; GramRift's Go runtime does not depend on Python or Markdown.
