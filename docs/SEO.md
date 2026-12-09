# Repository discoverability and search indexing

Repository About fields are configured by a maintainer in GitHub's About gear (not through repository files). Recommended description:

> Self-hosted Instagram DM gateway written in Go, with REST API, signed webhooks, real-time messaging, multi-account inbox and a web dashboard.

Website: use the verified custom Pages domain, or https://valentinohrynt.github.io/GramRift/ until the domain is active.

Topics (use relevant terms, not unrelated brands): instagram, instagram-api, instagram-dm, messaging-api, gateway, golang, go, rest-api, webhooks, self-hosted, docker, websocket, sqlite, direct-messaging, multi-account, open-source.

The documentation build uses the configured GitHub Pages base URL for canonical links and sitemap entries, with the default project URL as the local fallback. It emits distinct titles and descriptions, Open Graph and Twitter card metadata, JSON-LD describing the website and source code, sitemap.xml and robots.txt. On a project URL under github.io, robots.txt at the project path is not a host-level robots policy; use Search Console with the canonical sitemap. The custom domain serves robots.txt at the root.

Once the custom domain is verified and HTTPS is working, use Google Search Console to add a URL-prefix property for the canonical HTTPS site (or verify a domain property using its supplied DNS TXT record), submit sitemap.xml, and request indexing of the home page. A sitemap and metadata help discovery but do not guarantee indexing, placement, or a particular snippet. Keep the experimental/unofficial status visible and never represent GramRift as a Meta product.
