#!/usr/bin/env python
"""Smoke test that imports cleanly and exposes the routes.

Run with:
    python test_main.py
"""

import importlib
import sys

def main() -> int:
    print("importing main ...", end=" ", flush=True)
    mod = importlib.import_module("main")
    print("ok")

    routes = sorted(getattr(mod.app, "routes", []))
    needed = {"POST /generate-qr", "POST /validate-qr", "GET /health", "GET /metrics"}
    found = {f"{m.__class__.__name__.replace('Route','').upper()} {getattr(m, 'path', '?')}"
             for m in routes
             if getattr(m, "methods", None)}
    print(f"routes available: {len(routes)}")
    missing = needed - found
    if missing:
        print(f"MISSING routes: {missing}", file=sys.stderr)
        return 1
    print("all expected routes present")
    return 0

if __name__ == "__main__":
    sys.exit(main())
