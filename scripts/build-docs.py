"""Generate the static documentation site from the canonical Markdown sources."""
from pathlib import Path
import re
import html
import shutil
import markdown

root = Path(__file__).resolve().parents[1]
out = root / "_site"
out.mkdir(exist_ok=True)
pages = [("DASHBOARD", "Dashboard guide"), ("API", "REST API & webhooks"), ("CONFIGURATION", "Configuration"), ("DOCTOR", "Doctor AI"), ("TROUBLESHOOTING", "Troubleshooting"), ("HOST-MAINTENANCE", "Host maintenance"), ("PROTOCOL", "Protocol"), ("LIVE-ACCEPTANCE", "Live acceptance")]
repo = "https://github.com/valentinohrynt/GramRift"
shutil.copyfile(root / "cmd/gramrift/logo.svg", out / "logo.svg")
(out / ".nojekyll").touch()

def links(match):
    url = match.group(1)
    if url.startswith("../README.md"):
        return 'href="' + repo + "/blob/develop/gramrift-next/README.md" + url[len("../README.md"):] + '"'
    if url.startswith("../"):
        return 'href="' + repo + "/blob/develop/gramrift-next/" + url[3:] + '"'
    return 'href="' + re.sub(r'\.md(?=#|$)', '.html', url) + '"'

style = """*{box-sizing:border-box}body{margin:0;font:15px/1.65 system-ui,sans-serif;background:#f0f0f0;color:#17171b}header{background:#08090b;color:white;padding:16px 5%;display:flex;align-items:center;gap:12px}header img{width:36px;height:36px}header strong{font-size:23px}header a{color:white;margin-left:auto}main{display:grid;grid-template-columns:230px minmax(0,1fr);max-width:1350px;margin:auto;gap:20px;padding:24px}nav,article{background:white;border:1px solid #dedfe2;border-radius:15px;padding:20px;min-width:0}nav{align-self:start;position:sticky;top:18px}nav a{display:block;padding:8px 10px;border-radius:999px;text-decoration:none;color:#222}nav a[aria-current=page]{background:#080812;color:white}article{padding:clamp(20px,4vw,46px)}article h1{font-size:2rem;line-height:1.2;margin-top:0}h2{margin-top:2em;border-bottom:1px solid #e5e5e5;padding-bottom:8px}h3{margin-top:1.6em}a{color:#245fae}table{border-collapse:collapse;width:100%;font-size:.9rem;display:block;overflow:auto}th,td{padding:10px 12px;text-align:left;border-bottom:1px solid #dedfe2;vertical-align:top}th{background:#f0f1f2}pre{padding:14px;background:#f0f1f2;border-radius:8px;overflow:auto}code{overflow-wrap:anywhere}blockquote{margin-left:0;padding:8px 16px;border-left:3px solid #4588ef;background:#f5f7fb}footer{padding:20px;text-align:center;color:#666}@media(max-width:760px){main{display:block;padding:12px}nav{position:static;display:flex;flex-wrap:wrap;gap:4px;margin-bottom:12px;padding:12px}nav a{font-size:13px}article{padding:18px}header{padding:12px}article h1{font-size:1.6rem}}"""
(out / "style.css").write_text(style, encoding="utf-8")
for slug, title in pages:
    source = (root / "docs" / (slug + ".md")).read_text(encoding="utf-8")
    content = markdown.markdown(source, extensions=["tables", "fenced_code", "toc"])
    content = re.sub(r'href="([^"]+)"', links, content)
    nav = "".join(f'<a href="{s}.html"'+(' aria-current="page"' if s == slug else '')+f'>{html.escape(t)}</a>' for s,t in pages)
    page = f'<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{html.escape(title)} · GramRift</title><link rel="icon" href="logo.svg"><link rel="stylesheet" href="style.css"></head><body><header><img src="logo.svg" alt=""><strong>GramRift Docs</strong><a href="{repo}">GitHub ↗</a></header><main><nav aria-label="Documentation">{nav}</nav><article>{content}</article></main><footer>Experimental Instagram gateway · Documentation generated from repository Markdown</footer></body></html>'
    (out / (slug + ".html")).write_text(page, encoding="utf-8")
shutil.copyfile(out / "DASHBOARD.html", out / "index.html")
