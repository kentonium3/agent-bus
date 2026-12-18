"""Check relative links and images in Markdown files resolve (NFR-004). Issue links are checked with gh."""
import sys, re, os, subprocess
bad = 0
link = re.compile(r'!?\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)|<img[^>]+src="([^"]+)"')
issues = set()
for md in sys.argv[1:]:
    base = os.path.dirname(md)
    text = open(md, encoding="utf-8").read()
    text = re.sub(r"```.*?```", "", text, flags=re.S)
    for m in link.finditer(text):
        target = m.group(1) or m.group(2)
        if re.match(r"^[a-z]+:", target):
            if "github.com" in target: print(f"{md}: absolute GitHub link {target} (use relative)"); bad += 1
            continue
        if target.startswith("#"): continue
        path = target.split("#")[0]
        mi = re.match(r"^(\.\./)+issues/(\d+)$", path)
        if mi:
            depth = path.count("../")
            want = len([p for p in os.path.normpath(md).split(os.sep)[:-1]]) + 2
            if depth != want: print(f"{md}: {target} has {depth} '../', needs {want}"); bad += 1
            issues.add(mi.group(2)); continue
        full = os.path.normpath(os.path.join(base, path))
        if not os.path.exists(full): print(f"{md}: broken link {target}"); bad += 1
for n in sorted(issues, key=int):
    r = subprocess.run(["gh", "issue", "view", n, "--json", "state", "--jq", ".state"], capture_output=True, text=True)
    if r.returncode != 0: print(f"issue {n}: not found"); bad += 1
    else: print(f"issue {n}: {r.stdout.strip()}")
print("links: ok" if not bad else f"links: {bad} problem(s)")
sys.exit(1 if bad else 0)
