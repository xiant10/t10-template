# Workbench in a real browser: workbench-ui.cjs, run in Playwright's image so nothing needs
# installing. make smoke runs this with its helpers (check, cfg, ...); only on local, where the
# bootstrap admin can sign in with a password. On the host's network, because Workbench sends the
# browser to auth-server at its local address. SMOKE_UI=0 skips it, as CI does.
import json
import os
import pathlib
import subprocess

import lib

PLAYWRIGHT = "mcr.microsoft.com/playwright:v1.49.1-noble@sha256:70e367e0cbf60340a5b5fd562f6247a34eb3196efab9f88a3dd56482d9fe09d2"

if os.environ.get("SMOKE_UI", "1") != "0":
    hooks = pathlib.Path(lib.FOUNDATION) / "hooks"
    env = {
        "WORKBENCH": f"http://127.0.0.1:{cfg['WORKBENCH_PORT']}",  # noqa: F821 (make smoke's)
        "ADMIN": os.environ.get("AUTH_SETUP_ADMIN", "admin@acme.example"),
        "PASSWORD": lib.secret_values(os.environ.get("ENV", "local"))["AUTH_ADMIN_PASSWORD"],
        "TENANT": os.environ.get("AUTH_SETUP_TENANT_ID", "ten_acme"),
    }
    # playwright-core has no browser of its own to fetch: the image's, in /ms-playwright, match it.
    script = "npm i --silent --no-save --no-audit --no-fund --prefix /tmp/pw playwright-core@1.49.1 >&2 && NODE_PATH=/tmp/pw/node_modules node /hooks/workbench-ui.cjs"
    args = ["docker", "run", "--rm", "--network", "host", "--ipc", "host", "-v", f"{hooks}:/hooks:ro"]
    for k in env:
        args += ["-e", k]
    r = subprocess.run(args + [PLAYWRIGHT, "sh", "-c", script], capture_output=True, text=True, timeout=300, env=dict(os.environ, **env))
    results = [json.loads(line) for line in r.stdout.splitlines() if line.startswith("{")]
    for x in results:
        check(x["name"], x["ok"], x["detail"])  # noqa: F821 (make smoke's)
    if not results:
        check("Workbench in a browser", False, (r.stdout + r.stderr).strip()[-400:])  # noqa: F821
