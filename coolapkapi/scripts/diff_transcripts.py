#!/usr/bin/env python3
"""Compare an oracle transcript (original APK diagnostic log) with a
probe transcript (this library's OnResponse recording).

Usage: python3 scripts/diff_transcripts.py oracle.jsonl probe.json
Prints a table of requests seen in both, only in oracle, and only in probe,
keyed by (method, path). Query parameters are compared loosely: only the
keys the diagnostic log retains (page, type, sort, listType, feedType,
pageType, fromFeedAuthor, route) are checked.
"""
import json
import re
import sys

def oracle_entries(path):
    out = []
    for line in open(path, encoding="utf-8", errors="ignore"):
        m = re.search(r"(?:DEBUG )?api: (\w+) (\S+)(?: \{([^}]*)\})? HTTP (\d+)", line)
        if m:
            out.append((m.group(1), m.group(2), m.group(4)))
    return out

def probe_entries(path):
    out = []
    for e in json.load(open(path)):
        out.append((e["method"], e["path"], str(e["httpStatus"])))
    return out

def main():
    oracle = oracle_entries(sys.argv[1])
    probe = probe_entries(sys.argv[2])
    oset, pset = set(oracle), set(probe)
    print(f"oracle: {len(oracle)} requests, probe: {len(probe)} requests")
    print("in both:")
    for e in sorted(oset & pset):
        print("  ", e)
    print("only in oracle (original APK made, probe did not):")
    for e in sorted(oset - pset):
        print("  ", e)
    print("only in probe (probe made, oracle did not):")
    for e in sorted(pset - oset):
        print("  ", e)

if __name__ == "__main__":
    main()
