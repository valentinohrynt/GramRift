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
    ("TROUBLESHOOTING", "Troubleshooting", "docs/TROUBLESHOOTING.md"),
    ("PROTOCOL", "Protocol", "docs/PROTOCOL.md"),
    ("LIVE-ACCEPTANCE", "Live acceptance", "docs/LIVE-ACCEPTANCE.md"),
    ("DOCUMENTATION", "Documentation publishing", "docs/README.md"),
    ("SEO", "Search indexing", "docs/SEO.md"),
    ("THIRD-PARTY-NOTICES", "Third-party notices", "THIRD_PARTY_NOTICES.md"),
]
by_path = {path: slug for slug, _, path in pages}
expected = {"README.md", "THIRD_PARTY_NOTICES.md"} | {p.relative_to(root).as_posix() for p in (root / "docs").rglob("*.md")}
assert set(by_path) == expected, "Update the documentation manifest for added or removed Markdown files"
descriptions = {
    "GETTING-STARTED": "Install and update GramRift, a self-hosted Instagram DM gateway written in Go, on Windows or Linux Docker; learn its features and integration examples.",
    "CONFIGURATION": "GramRift environment variables, profile isolation, server settings, authentication and webhook configuration.",
    "DASHBOARD": "Complete GramRift dashboard guide: inbox, accounts, webhooks, events, API, operations and Doctor AI.",
    "API": "Instagram DM REST API and signed webhook reference, authentication, message identifiers, endpoints and integration examples.",
    "DOCTOR": "Local gateway diagnostics and optional read-only OpenRouter BYOK AI troubleshooting.",
    "HOST-MAINTENANCE": "Linux Docker deployment, private remote browser access, HTTPS, encrypted backups, updates and rollback.",
    "TROUBLESHOOTING": "Resolve connection, session, media upload, event, authentication and webhook delivery issues.",
    "PROTOCOL": "Experimental Instagram web messaging protocol, DGW and Iris transport maintenance.",
    "LIVE-ACCEPTANCE": "Controlled live acceptance checklist for messaging, webhooks and session capabilities.",
    "DOCUMENTATION": "Build and publish the GramRift Markdown documentation website.",
    "SEO": "Repository discoverability, sitemap and search indexing configuration.",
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

style = """*{box-sizing:border-box}html{scroll-behavior:smooth;scroll-padding-top:84px}body{margin:0;font:15px/1.65 system-ui,sans-serif;background:#f0f0f0;color:#17171b}header{position:sticky;top:0;z-index:3;background:#08090b;color:white;padding:12px 5%;display:flex;align-items:center;gap:12px}header img{width:36px;height:36px}header strong{font-size:21px}header a{color:white;margin-left:auto}main{display:grid;grid-template-columns:265px minmax(0,1fr);max-width:1500px;margin:auto;gap:20px;padding:24px}nav,article{background:white;border:1px solid #dedfe2;border-radius:15px;padding:20px;min-width:0}nav{align-self:start;position:sticky;top:84px;max-height:calc(100dvh - 100px);overflow:auto}nav a{display:block;padding:6px 9px;border-radius:8px;text-decoration:none;color:#222;font-size:13px}nav a:hover{background:#eceef0}nav details{margin:3px 0}nav summary{cursor:pointer;font-weight:600;font-size:13px;padding:7px}nav .sub{padding-left:12px;color:#62646b}article{padding:clamp(20px,4vw,46px)}article h1{font-size:2rem;line-height:1.2;margin-top:0}article section{padding-bottom:28px;margin-bottom:34px;border-bottom:1px solid #ddd;scroll-margin-top:10px}article section:last-child{border:0;margin:0}h2{margin-top:2em;border-bottom:1px solid #e5e5e5;padding-bottom:8px}h3{margin-top:1.6em}a{color:#245fae}table{border-collapse:collapse;width:100%;font-size:.9rem;display:block;overflow:auto}th,td{padding:10px 12px;text-align:left;border-bottom:1px solid #dedfe2;vertical-align:top}th{background:#f0f1f2}pre{padding:14px;background:#f0f1f2;border-radius:8px;overflow:auto}code{overflow-wrap:anywhere}img{max-width:100%;height:auto}blockquote{margin-left:0;padding:8px 16px;border-left:3px solid #4588ef;background:#f5f7fb}footer{padding:20px;text-align:center;color:#666}.source{font-size:12px;color:#666;margin:0 0 15px}.quick-links{display:flex;gap:8px;flex-wrap:wrap;margin:12px 0 24px}.quick-links a{padding:7px 12px;border:1px solid #ddd;border-radius:999px;color:#17171b;text-decoration:none;font-size:13px}.quick-links a:first-child{background:#080812;color:white}@media(max-width:760px){html{scroll-padding-top:70px}main{display:block;padding:12px}nav{position:static;max-height:none;margin-bottom:12px;padding:12px}article{padding:18px}header{padding:10px 12px}article h1{font-size:1.6rem}}@media(prefers-reduced-motion:reduce){html{scroll-behavior:auto}}"""
(out / "style.css").write_text(style, encoding="utf-8")
rendered = {slug: render(slug, path) for slug, _, path in pages}

def toc_items(tokens, slug):
    links = []
    for token in tokens:
        if token["level"] in (2, 3):
            links.append('<a class="sub" href="#' + anchor(slug) + '--' + html.escape(token["id"], quote=True) + '">' + html.escape(html.unescape(token["name"])) + '</a>')
        links.extend(toc_items(token["children"], slug))
    return links

nav = "".join('<details' + (' open' if slug == "GETTING-STARTED" else '') + '><summary>' + html.escape(title) + '</summary><a href="#' + anchor(slug) + '">Entire section</a>' + "".join(toc_items(rendered[slug][1], slug)) + '</details>' for slug, title, _ in pages)
nav = '<a href="#getting-started--quick-start"><strong>Quick start</strong></a>' + nav
quick = '<div class="quick-links"><a href="#getting-started--quick-start">Install GramRift</a><a href="#configuration">Configuration</a><a href="#dashboard">Dashboard</a><a href="#api">API reference</a></div>'
def wrap_section(slug, path):
    return '<section id="' + anchor(slug) + '"><p class="source">Source: <a href="' + repo + '/blob/' + revision + '/' + path + '">' + html.escape(path) + '</a></p>' + rendered[slug][0] + '</section>'

def page_html(title, description, canonical, content, sidebar):
    structured = {"@context": "https://schema.org", "@type": "WebPage", "name": title, "description": description, "url": canonical, "isPartOf": {"@type": "WebSite", "name": "GramRift Documentation", "url": site + "/"}}
    schema = json.dumps(structured, ensure_ascii=True).replace("<", "\\u003c")
    q = lambda value: html.escape(value, quote=True)
    return f'<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{q(title)}</title><meta name="description" content="{q(description)}"><meta name="robots" content="index,follow"><link rel="canonical" href="{q(canonical)}"><meta property="og:title" content="{q(title)}"><meta property="og:description" content="{q(description)}"><meta property="og:url" content="{q(canonical)}"><meta property="og:type" content="website"><meta name="twitter:card" content="summary"><meta name="twitter:title" content="{q(title)}"><meta name="twitter:description" content="{q(description)}"><script type="application/ld+json">{schema}</script><link rel="icon" href="logo.svg"><link rel="stylesheet" href="style.css"></head><body><header><img src="logo.svg" alt=""><strong>GramRift Docs</strong><a href="{repo}">GitHub ↗</a></header><main><nav aria-label="Documentation">{sidebar}</nav><article>{content}</article></main><footer>Experimental Instagram gateway · All documentation generated from repository Markdown</footer></body></html>'

all_content = '<h1>GramRift documentation</h1><p>Installation, configuration, dashboard, API and operations in one complete manual.</p>' + quick + "".join(wrap_section(slug, path) for slug, _, path in pages)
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
