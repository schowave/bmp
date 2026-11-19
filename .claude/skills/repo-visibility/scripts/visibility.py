"""Shows or sets the visibility of the GitHub repository and the Docker Hub
repository schowave/bmp together, then checks what an anonymous visitor sees.

    python3 -I visibility.py status
    python3 -I visibility.py private
    python3 -I visibility.py public

Docker Hub credentials: $DOCKERHUB_USERNAME and $DOCKERHUB_TOKEN, else the
docker.io entry of podman's ~/.config/containers/auth.json. They are never
printed.
"""
import base64
import json
import os
import subprocess
import sys
import urllib.error
import urllib.request

REPO = "schowave/bmp"
HUB = "schowave/bmp"
PAGES = "https://schowave.github.io/bmp/"
DMG = f"https://github.com/{REPO}/releases/latest/download/bmp-macos.dmg"
HUB_API = f"https://hub.docker.com/v2/repositories/{HUB}/"


def http(url, data=None, method="GET", token=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    body = json.dumps(data).encode() if data is not None else None
    req = urllib.request.Request(url, data=body, method=method, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            raw = resp.read()
            return resp.status, (json.loads(raw) if raw else {})
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode(errors="replace")[:200]
    except urllib.error.URLError as e:
        return 0, str(e.reason)


def anonymous_status(url):
    # HEAD with redirects; GitHub's release download redirects to a CDN.
    req = urllib.request.Request(url, method="HEAD")
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            return resp.status
    except urllib.error.HTTPError as e:
        return e.code
    except urllib.error.URLError:
        return 0


def gh(*args, check=True):
    r = subprocess.run(["gh", *args], capture_output=True, text=True)
    if check and r.returncode != 0:
        sys.exit(f"gh {' '.join(args)}: {r.stderr.strip()}")
    return r


def hub_credentials():
    user, token = os.environ.get("DOCKERHUB_USERNAME"), os.environ.get("DOCKERHUB_TOKEN")
    if user and token:
        return user, token
    path = os.path.expanduser("~/.config/containers/auth.json")
    try:
        auth = json.load(open(path))["auths"]["docker.io"]["auth"]
    except (OSError, KeyError, ValueError):
        sys.exit("No Docker Hub credentials: set DOCKERHUB_USERNAME/DOCKERHUB_TOKEN "
                 "or run `podman login docker.io`.")
    user, token = base64.b64decode(auth).decode().split(":", 1)
    return user, token


def hub_login():
    user, secret = hub_credentials()
    st, d = http("https://hub.docker.com/v2/users/login",
                 {"username": user, "password": secret}, "POST")
    if st != 200:
        sys.exit(f"Docker Hub login failed: HTTP {st}")
    return d["token"]


def set_visibility(private):
    word = "private" if private else "public"
    gh("repo", "edit", REPO, "--visibility", word,
       "--accept-visibility-change-consequences")
    print(f"GitHub: {REPO} set to {word}")
    token = hub_login()
    # PATCH on the repository ignores is_private; the privacy endpoint sets it.
    st, d = http(HUB_API + "privacy/", {"is_private": private}, "POST", token)
    if st != 200:
        sys.exit(f"Docker Hub privacy failed: HTTP {st} {d}")
    print(f"Docker Hub: {HUB} set to {word}")
    if not private:
        # Making the repository private deletes the Pages site on the free plan.
        r = gh("api", f"repos/{REPO}/pages", check=False)
        if r.returncode != 0:
            gh("api", "-X", "POST", f"repos/{REPO}/pages", "-f", "build_type=workflow")
            print("GitHub Pages: re-created with build type GitHub Actions; "
                  "run the Pages workflow to publish the site again.")


def status():
    vis = json.loads(gh("repo", "view", REPO, "--json", "visibility").stdout)["visibility"]
    print(f"GitHub repository:          {vis}")
    st, _ = http(HUB_API)
    print(f"Docker Hub (anonymous API): {'PUBLIC' if st == 200 else f'not visible (HTTP {st})'}")
    pages = gh("api", f"repos/{REPO}/pages", "--jq", ".build_type", check=False)
    print(f"Pages configured:           {pages.stdout.strip() if pages.returncode == 0 else 'no'}")
    print(f"Website (anonymous):        HTTP {anonymous_status(PAGES)}")
    print(f"Mac download (anonymous):   HTTP {anonymous_status(DMG)}")


def main():
    cmd = sys.argv[1] if len(sys.argv) > 1 else "status"
    if cmd in ("private", "public"):
        set_visibility(cmd == "private")
    elif cmd != "status":
        sys.exit(__doc__)
    status()


if __name__ == "__main__":
    main()
