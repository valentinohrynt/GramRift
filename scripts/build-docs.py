"""Build the complete single-page manual and individual deep-link articles from Markdown."""
from pathlib import Path
import html
import json
import os
import posixpath
import re
import shutil
from html.parser import HTMLParser
from urllib.parse import urlsplit
from xml.etree import ElementTree as ET
import markdown

root = Path(__file__).resolve().parents[1]
out = root / "_site"
out.mkdir(exist_ok=True)
repo = "https://github.com/valentinohrynt/GramRift"
site = os.environ.get("SITE_URL", "").rstrip("/") or "https://valentinohrynt.github.io/GramRift"
revision = os.environ.get("GITHUB_SHA", "main")
# All Markdown is authoritative; fail if a new guide is not represented.
pages = [
    ("GETTING-STARTED", "Installation & quick start", "README.md"),
    ("CONFIGURATION", "Configuration", "docs/CONFIGURATION.md"),
    ("DASHBOARD", "Dashboard guide", "docs/DASHBOARD.md"),
    ("API", "REST API & webhooks", "docs/API.md"),
    ("DOCTOR", "Doctor AI", "docs/DOCTOR.md"),
    ("HOST-MAINTENANCE", "Host maintenance", "docs/HOST-MAINTENANCE.md"),
    ("WINDOWS-DOCKER", "Windows Docker Desktop", "docs/WINDOWS-DOCKER.md"),
    ("TROUBLESHOOTING", "Troubleshooting", "docs/TROUBLESHOOTING.md"),
    ("REPAIR-GUIDE", "Repair Center guide", "docs/REPAIR-GUIDE.md"),
    ("PROTOCOL", "Protocol maintenance", "docs/PROTOCOL.md"),
    ("AUTOPILOT", "Autopilot & shared updates", "docs/AUTOPILOT.md"),
    ("LIVE-ACCEPTANCE", "Live acceptance", "docs/LIVE-ACCEPTANCE.md"),
    ("AUTOPILOT-LIVE-ACCEPTANCE", "Autopilot live acceptance", "docs/AUTOPILOT-LIVE-ACCEPTANCE.md"),
    ("AUTOPILOT-ACCEPTANCE", "Autopilot acceptance status", "docs/AUTOPILOT-ACCEPTANCE.md"),
    ("AUTOPILOT-BASELINE", "Autopilot baseline (historical)", "docs/AUTOPILOT-BASELINE.md"),
    ("DOCUMENTATION", "Documentation publishing", "docs/README.md"),
    ("SEO", "Search indexing", "docs/SEO.md"),
    ("THIRD-PARTY-NOTICES", "Third-party notices", "THIRD_PARTY_NOTICES.md"),
]
by_path = {path: slug for slug, _, path in pages}
expected = {"README.md", "THIRD_PARTY_NOTICES.md"} | {p.relative_to(root).as_posix() for p in (root / "docs").rglob("*.md")}
assert set(by_path) == expected, "Update the documentation manifest for added or removed Markdown files"
descriptions = {
    "GETTING-STARTED": "Install and update GramRift, a self-hosted Instagram DM gateway written in Go, on Windows or Linux Docker; learn its features and integration examples.",
    "CONFIGURATION": "GramRift environment variables, profile isolation, server settings, authentication, webhook behavior and storage.",
    "DASHBOARD": "Complete GramRift dashboard guide: inbox, accounts, webhooks, events, API explorer, operations, Repair Center and Doctor.",
    "API": "Instagram DM REST API and signed webhook reference, authentication, scopes, identifiers, retries, payloads and integration examples.",
    "DOCTOR": "Local gateway diagnostics and optional read-only OpenRouter BYOK AI troubleshooting.",
    "HOST-MAINTENANCE": "Linux Docker deployment, private remote browser access, HTTPS, encrypted backups, local builds and digest-pinned rollback.",
    "WINDOWS-DOCKER": "Windows Docker Desktop bridge deployment with loopback dashboard and noVNC, secure setup, persistent storage, backup, restore and update procedures.",
    "TROUBLESHOOTING": "Resolve connection, session, media, retry, event, authentication, webhook queue and maintenance issues.",
    "REPAIR-GUIDE": "Feature-by-feature guided checks for GramRift Repair Center and safe test content.",
    "PROTOCOL": "Experimental Instagram web protocol maintenance, sanitized capture, adaptive read validation, evidence and rollback.",
    "AUTOPILOT": "Opt-in bounded protocol maintenance, budgets, cooldowns, reviewed shared updates and the passive acceptance recorder.",
    "LIVE-ACCEPTANCE": "Controlled live acceptance checklist for messaging, webhooks and session capabilities.",
    "AUTOPILOT-LIVE-ACCEPTANCE": "Pending authorized live evidence ledger for Autopilot and reviewed shared updates.",
    "AUTOPILOT-ACCEPTANCE": "Autopilot implementation status, historical verification checkpoints and deferred live checks.",
    "AUTOPILOT-BASELINE": "Historical pre-implementation Autopilot integration audit retained for traceability.",
    "DOCUMENTATION": "Build the GramRift Markdown documentation website manually and understand local publishing.",
    "SEO": "Repository discoverability, sitemap and manual search indexing configuration.",
    "THIRD-PARTY-NOTICES": "GramRift third-party references, attribution and notices.",
}
shutil.copyfile(root / "cmd/gramrift/logo.svg", out / "logo.svg")
(out / ".nojekyll").touch()
def anchor(slug):
    return slug.lower()

def local_url(url, source, slug):
    # Keep remote URLs, local gateway examples and email links untouched.
    parts = urlsplit(html.unescape(url))
    if parts.scheme or parts.netloc or url.startswith("/"):
        return url
    if not parts.path:
        return "#" + anchor(slug) + ("--" + parts.fragment if parts.fragment else "")
    target = posixpath.normpath(posixpath.join(posixpath.dirname(source), parts.path))
    if target in by_path:
        return "#" + anchor(by_path[target]) + ("--" + parts.fragment if parts.fragment else "")
    if target == "cmd/gramrift/logo.svg":
        return "logo.svg"
    return repo + "/blob/" + revision + "/" + target + ("#" + parts.fragment if parts.fragment else "")

def render(slug, source):
    raw = (root / source).read_text(encoding="utf-8")
    # README's centered HTML wrapper also contains Markdown badges and links.
    # Enable Markdown inside that wrapper; preserve the source text and all headings.
    raw = raw.replace('<div align="center">', '<div align="center" markdown="1">', 1) if source == "README.md" else raw
    md = markdown.Markdown(extensions=["tables", "fenced_code", "toc", "md_in_html"])
    body = md.convert(raw)
    body = re.sub(r'\bid="([^"]+)"', lambda m: 'id="' + anchor(slug) + "--" + m.group(1) + '"', body)
    body = re.sub(r'\b(href|src)="([^"]+)"', lambda m: m.group(1) + '="' + html.escape(local_url(m.group(2), source, slug), quote=True) + '"', body)
    return body, md.toc_tokens

# Publish local static assets with revision URLs to prevent stale styles after deploy.
shutil.copyfile(root / "scripts/docs-ui.css", out / "style.css")
shutil.copyfile(root / "scripts/docs-ui.js", out / "docs-ui.js")
asset_revision = revision[:12]
landing = "<div class=\"landing\"><section class=\"hero\"><div class=\"eyebrow\"><i></i> Open-source · Self-hosted · Go</div><h1><span><b>Connect your world</b></span><span><b>with GramRift.</b></span></h1><p>Build on an Instagram messaging gateway you control. Install, configure and integrate with the complete developer documentation.</p><div class=\"hero-actions\"><a class=\"btn violet\" href=\"#getting-started--quick-start\">Get started <span aria-hidden=\"true\">↗</span></a><a class=\"btn outline\" href=\"#api\">Explore the API</a></div></section>\n<div class=\"art-stack\"><div class=\"art\"><svg viewBox=\"0 0 1100 500\" preserveAspectRatio=\"xMidYMid slice\" aria-hidden=\"true\" xmlns=\"http://www.w3.org/2000/svg\"><defs><radialGradient id=\"orb-shade\" cx=\".24\" cy=\".19\" r=\".9\"><stop stop-color=\"#fff6b4\"/><stop offset=\".37\" stop-color=\"#8ca5ed\"/><stop offset=\".75\" stop-color=\"#5847bf\"/><stop offset=\"1\" stop-color=\"#24105e\"/></radialGradient><linearGradient id=\"pink-face\" x2=\".8\" y2=\"1\"><stop stop-color=\"#ffb3e5\"/><stop offset=\".5\" stop-color=\"#f66cbb\"/><stop offset=\"1\" stop-color=\"#e52e96\"/></linearGradient><linearGradient id=\"yellow-side\" x2=\"1\" y2=\"1\"><stop stop-color=\"#ffe955\"/><stop offset=\"1\" stop-color=\"#f96a19\"/></linearGradient><linearGradient id=\"tile-face\" x2=\"1\" y2=\"1\"><stop stop-color=\"#a98bff\"/><stop offset=\"1\" stop-color=\"#4315c1\"/></linearGradient><pattern id=\"dots\" width=\"6\" height=\"6\" patternUnits=\"userSpaceOnUse\"><circle cx=\"1\" cy=\"1\" r=\".65\" fill=\"#fff\" opacity=\".24\"/></pattern><filter id=\"shadow-art\"><feDropShadow dx=\"8\" dy=\"18\" stdDeviation=\"12\" flood-color=\"#15033b\" flood-opacity=\".38\"/></filter></defs>\n<g opacity=\".45\" stroke=\"#e9d7ff\" fill=\"none\"><ellipse cx=\"320\" cy=\"238\" rx=\"221\" ry=\"113\" transform=\"rotate(-27 320 238)\"/><ellipse cx=\"320\" cy=\"238\" rx=\"245\" ry=\"155\" transform=\"rotate(32 320 238)\"/><ellipse cx=\"943\" cy=\"429\" rx=\"108\" ry=\"32\" transform=\"rotate(-12 943 429)\"/><path d=\"M40 105Q330 -55 576 100T1074 20\"/></g><g class=\"orbit-spin\"><circle cx=\"104\" cy=\"238\" r=\"8\" fill=\"#fbe74b\"/><circle cx=\"532\" cy=\"238\" r=\"4\" fill=\"#fba5df\"/></g>\n<g class=\"orb-float\" filter=\"url(#shadow-art)\"><circle cx=\"320\" cy=\"225\" r=\"145\" fill=\"url(#orb-shade)\"/><circle cx=\"320\" cy=\"225\" r=\"145\" fill=\"url(#dots)\" opacity=\".5\"/><path d=\"M180 240Q320 295 463 223\" fill=\"none\" stroke=\"#d1c8f8\" stroke-width=\"2\" opacity=\".6\"/><path d=\"M284 204l-4 13m65-12 4 13m-69 19q33 49 72-2\" fill=\"none\" stroke=\"#21133f\" stroke-width=\"5\" stroke-linecap=\"round\"/><ellipse cx=\"320\" cy=\"358\" rx=\"111\" ry=\"14\" fill=\"#20096b\" opacity=\".18\"/></g>\n<g class=\"tile-float\" filter=\"url(#shadow-art)\"><g transform=\"translate(655 71) rotate(-12 122 103)\"><rect x=\"10\" y=\"19\" width=\"242\" height=\"195\" rx=\"39\" fill=\"url(#yellow-side)\"/><rect width=\"242\" height=\"195\" rx=\"39\" fill=\"url(#pink-face)\"/><path d=\"M37 48h167v90H92l-43 35v-35H37z\" fill=\"#4b0ab3\"/><circle cx=\"81\" cy=\"92\" r=\"8\" fill=\"#fbb8e7\"/><circle cx=\"120\" cy=\"92\" r=\"8\" fill=\"#fbb8e7\"/><circle cx=\"159\" cy=\"92\" r=\"8\" fill=\"#fbb8e7\"/></g><g transform=\"translate(570 270) rotate(12 95 62)\"><rect x=\"9\" y=\"13\" width=\"184\" height=\"125\" rx=\"22\" fill=\"#2b075f\"/><rect width=\"184\" height=\"125\" rx=\"22\" fill=\"url(#tile-face)\"/><path d=\"M74 39 47 62l27 23m37-46 27 23-27 23m-13-55-13 65\" fill=\"none\" stroke=\"#f1e5ff\" stroke-width=\"8\" stroke-linecap=\"round\" stroke-linejoin=\"round\"/></g></g><g class=\"star\" fill=\"#ffdf42\"><path d=\"M959 83q7 28 32 33-25 6-32 33-7-27-32-33 25-5 32-33Z\"/><circle cx=\"575\" cy=\"51\" r=\"8\"/><circle cx=\"1021\" cy=\"260\" r=\"6\"/></g><path d=\"M835 352l53 59-80 21z\" fill=\"url(#yellow-side)\" opacity=\".9\"/><circle cx=\"919\" cy=\"351\" r=\"25\" fill=\"none\" stroke=\"#eac8ff\" opacity=\".7\"/></svg><div class=\"art-label\">Messaging infrastructure<strong>One gateway.<br>More possibilities.</strong></div></div></div>\n<section class=\"features\"><h2 data-reveal>From setup to integration.</h2><p data-reveal>Everything you need to work with GramRift, in one continuous guide.</p><div class=\"feature-grid\">\n<a class=\"feature-card\" href=\"#getting-started--quick-start\" data-reveal><h3>Install and run<br>your own gateway</h3><div class=\"feature-art\"><small>Installation</small><strong>01</strong><svg viewBox=\"0 0 120 120\" aria-hidden=\"true\"><rect x=\"14\" y=\"23\" width=\"91\" height=\"72\" rx=\"15\" fill=\"#ffb75e\"/><rect x=\"8\" y=\"14\" width=\"91\" height=\"72\" rx=\"15\" fill=\"#fff0b5\"/><path d=\"m35 39 15 12-15 12m23 0h20\" stroke=\"#d45c15\" stroke-width=\"7\" fill=\"none\" stroke-linecap=\"round\"/></svg><span class=\"arrow\">↗</span></div></a>\n<a class=\"feature-card\" href=\"#configuration\" data-reveal><h3>Configure, manage<br>and monitor</h3><div class=\"feature-art\"><small>Configuration</small><strong>02</strong><svg viewBox=\"0 0 120 120\" aria-hidden=\"true\"><circle cx=\"65\" cy=\"63\" r=\"46\" fill=\"#a82982\"/><circle cx=\"58\" cy=\"54\" r=\"46\" fill=\"#ffbde6\"/><path d=\"M35 37h46M35 54h46M35 71h46\" stroke=\"#a82982\" stroke-width=\"5\" stroke-linecap=\"round\"/><circle cx=\"50\" cy=\"37\" r=\"7\" fill=\"#a82982\"/><circle cx=\"68\" cy=\"54\" r=\"7\" fill=\"#a82982\"/><circle cx=\"45\" cy=\"71\" r=\"7\" fill=\"#a82982\"/></svg><span class=\"arrow\">↗</span></div></a>\n<a class=\"feature-card\" href=\"#api\" data-reveal><h3>Connect your apps<br>with the REST API</h3><div class=\"feature-art\"><small>Integration</small><strong>03</strong><svg viewBox=\"0 0 120 120\" aria-hidden=\"true\"><rect x=\"19\" y=\"26\" width=\"87\" height=\"68\" rx=\"16\" fill=\"#3e0e88\"/><rect x=\"10\" y=\"16\" width=\"87\" height=\"68\" rx=\"16\" fill=\"#a886ff\"/><path d=\"m20 32 34 25 33-25\" fill=\"none\" stroke=\"#4b12ac\" stroke-width=\"6\" stroke-linejoin=\"round\"/><circle cx=\"94\" cy=\"26\" r=\"12\" fill=\"#fbdc43\"/></svg><span class=\"arrow\">↗</span></div></a>\n</div></section></div><div class=\"manual-title\" id=\"manual\"><h2>Developer documentation</h2><p>All installation, configuration and API instructions, generated directly from the Markdown source.</p></div>"

rendered = {slug: render(slug, path) for slug, _, path in pages}

def toc_items(tokens, slug):
    links = []
    for token in tokens:
        if token["level"] in (2, 3):
            links.append('<a class="sub" href="#' + anchor(slug) + "--" + html.escape(token["id"], quote=True) + '">' + html.escape(html.unescape(token["name"])) + '</a>')
        links.extend(toc_items(token["children"], slug))
    return links

nav = "".join('<details' + (' open' if slug == "GETTING-STARTED" else '') + '><summary>' + html.escape(title) + '</summary><a href="#' + anchor(slug) + '">Entire section</a>' + "".join(toc_items(rendered[slug][1], slug)) + '</details>' for slug, title, _ in pages)
nav = '<a href="#getting-started--quick-start"><strong>Quick start</strong></a>' + nav
quick = '<div class="quick-links"><a href="#getting-started--quick-start">Install GramRift</a><a href="#configuration">Configuration</a><a href="#dashboard">Dashboard</a><a href="#api">API reference</a></div>'
def wrap_section(slug, path):
    return '<section id="' + anchor(slug) + '"><p class="source">Source: <a href="' + repo + '/blob/' + revision + '/' + path + '">' + html.escape(path) + '</a></p>' + rendered[slug][0] + '</section>'

def page_html(title, description, canonical, content, sidebar):
    is_home = canonical == site + "/"
    prefix = "" if is_home else "index.html"
    intro = landing if is_home else ""
    structured = {"@context": "https://schema.org", "@type": "WebPage", "name": title, "description": description, "url": canonical, "isPartOf": {"@type": "WebSite", "name": "GramRift Documentation", "url": site + "/"}}
    schema = json.dumps(structured, ensure_ascii=True).replace("<", "\\u003c")
    q = lambda value: html.escape(value, quote=True)
    return f'<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{q(title)}</title><meta name="description" content="{q(description)}"><meta name="robots" content="index,follow"><link rel="canonical" href="{q(canonical)}"><meta property="og:title" content="{q(title)}"><meta property="og:description" content="{q(description)}"><meta property="og:url" content="{q(canonical)}"><meta property="og:type" content="website"><meta name="twitter:card" content="summary"><meta name="twitter:title" content="{q(title)}"><meta name="twitter:description" content="{q(description)}"><script type="application/ld+json">{schema}</script><link rel="icon" href="logo.svg"><link rel="stylesheet" href="style.css?v={asset_revision}"><script defer src="docs-ui.js?v={asset_revision}"></script></head><body><header class="site-header"><a class="brand" href="index.html"><img src="logo.svg" alt=""><strong>GramRift</strong></a><nav class="top-links" aria-label="Primary navigation"><a href="{prefix}#getting-started--quick-start">Installation</a><a href="{prefix}#configuration">Configuration</a><a href="{prefix}#dashboard">Dashboard</a><a href="{prefix}#api">API</a><a href="{prefix}#troubleshooting">Support</a></nav><div class="top-actions"><a href="{repo}">GitHub ↗</a><a class="btn" href="{prefix}#getting-started--quick-start">Get started</a></div></header>{intro}<main><nav class="manual-nav" aria-label="Documentation"><p class="nav-heading">Documentation</p><input type="search" id="docs-search" class="nav-search" aria-label="Filter documentation sections" placeholder="Find a section…">{sidebar}</nav><article>{content}</article></main><section class="closing"><h2>Start building with GramRift.</h2><a class="btn violet" href="{prefix}#getting-started--quick-start">Get started ↗</a><p>Self-hosted. Open-source. Experimental Instagram gateway.</p></section><footer><span>GramRift · Documentation generated from Markdown</span><a href="{repo}">View source on GitHub ↗</a></footer></body></html>'

all_content = "".join(wrap_section(slug, path) for slug, _, path in pages)
home = page_html("GramRift – Instagram DM Gateway | Complete Documentation", "Install, configure and integrate the self-hosted GramRift Instagram DM gateway. Complete installation, dashboard, API, webhooks, maintenance and troubleshooting guide.", site + "/", all_content, nav)
(out / "index.html").write_text(home, encoding="utf-8")

# Preserve existing deep-link URLs and individual search landing pages.
# All navigation and cross-document links on those pages return to the complete manual.
for slug, title, path in pages:
    single = wrap_section(slug, path)
    single = re.sub(r'href="#([^"]+)"', r'href="index.html#\1"', single)
    # Maintain old unprefixed heading fragments, e.g. API.html#webhooks.
    single = re.sub(r'(<h[1-6]\b[^>]*\bid="' + anchor(slug) + r'--([^"]+)"[^>]*>)', lambda m: '<span id="' + m.group(2) + '"></span>' + m.group(1), single)
    sidebar = re.sub(r'href="#([^"]+)"', r'href="index.html#\1"', nav)
    content = '<p><a href="index.html#' + anchor(slug) + '">← Open in the complete manual</a></p>' + single
    (out / (slug + ".html")).write_text(page_html(title + " | GramRift", descriptions[slug], site + "/" + slug + ".html", content, sidebar), encoding="utf-8")

urls = [site + "/"] + [site + "/" + slug + ".html" for slug, _, _ in pages]
ns = "http://www.sitemaps.org/schemas/sitemap/0.9"
ET.register_namespace("", ns)
urlset = ET.Element("{" + ns + "}urlset")
for url in urls:
    ET.SubElement(ET.SubElement(urlset, "{" + ns + "}url"), "{" + ns + "}loc").text = url
ET.ElementTree(urlset).write(out / "sitemap.xml", encoding="utf-8", xml_declaration=True)
(out / "robots.txt").write_text("User-agent: *\nAllow: /\nSitemap: " + site + "/sitemap.xml\n", encoding="utf-8")

# Validate every same-page anchor and the manifest before upload.
class Audit(HTMLParser):
    def __init__(self):
        super().__init__()
        self.ids = []
        self.refs = []
    def handle_starttag(self, tag, attrs):
        fields = dict(attrs)
        if "id" in fields:
            self.ids.append(fields["id"])
        if fields.get("href", "").startswith("#"):
            self.refs.append(fields["href"][1:])
audit = Audit()
audit.feed(home)
assert len(audit.ids) == len(set(audit.ids)), "Duplicate anchors"
missing = set(audit.refs) - set(audit.ids)
assert not missing, "Missing manual anchors: " + ", ".join(sorted(missing))
assert "getting-started--quick-start" in audit.ids
for slug, _, _ in pages:
    assert anchor(slug) in audit.ids
    assert (out / (slug + ".html")).is_file()
print(f"Built {len(pages)} Markdown sources, {len(urls)} sitemap URLs, {len(audit.ids)} valid manual anchors.")
