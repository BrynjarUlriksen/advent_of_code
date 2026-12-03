#!/usr/bin/env python3
"""Scaffold <year>/day<N>/{main.go,input.txt,demoinput.txt}. Usage: ./new.py [day] [year]"""
import argparse
import datetime
import os
import pathlib
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parent
ENV_FILE = ROOT / ".env"

MAIN_GO = """package main

func main() {
}
"""


def fetch_input(year: int, day: int) -> str:
    token = os.environ.get("AOC_SESSION", "")
    if not token and ENV_FILE.exists():
        for line in ENV_FILE.read_text().splitlines():
            if line.startswith("AOC_SESSION="):
                token = line.split("=", 1)[1].strip().strip('"')
    if not token:
        print("no token: add AOC_SESSION=... to .env")
        return ""
    req = urllib.request.Request(
        f"https://adventofcode.com/{year}/day/{day}/input",
        headers={
            "Cookie": f"session={token}",
            "User-Agent": "github.com/BrynjarUlriksen/advent_of_code new.py",
        },
    )
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.read().decode()
    except Exception as e:
        print(f"input fetch failed: {e}")
        return ""


def main() -> None:
    today = datetime.date.today()
    p = argparse.ArgumentParser()
    p.add_argument("day", type=int, nargs="?", default=today.day)
    p.add_argument("year", type=int, nargs="?", default=today.year)
    a = p.parse_args()

    d = ROOT / str(a.year) / f"day{a.day}"
    d.mkdir(parents=True, exist_ok=True)

    for name in ("main.go", "demoinput.txt", "input.txt"):
        f = d / name
        if f.exists():
            print("skip   ", f.relative_to(ROOT))
            continue
        content = {"main.go": MAIN_GO, "demoinput.txt": ""}.get(name)
        if content is None:
            content = fetch_input(a.year, a.day)
        f.write_text(content)
        print("created", f.relative_to(ROOT))


if __name__ == "__main__":
    main()
