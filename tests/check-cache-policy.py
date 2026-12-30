#!/usr/bin/env python3
"""Refuses +cache="never" on functions that return an object.

Dagger runs such a function again for every query on its result. A caller that
lists a returned directory and reads one file of it runs the function twice,
with everything it does: a playbook, a release, a terraform apply. With
+cache="session" every call from outside still runs, but only once.
"""

import glob
import re
import sys

ALLOWED = {
    # Only read, and have to see what the same session has pushed in between.
    ("git", "CloneGithub"),
    ("gitlab", "CloneWithToken"),
    # Two calls in one session have to return two keys.
    ("sops", "GenerateAgeKey"),
}

FUNCTION = re.compile(r"^((?://[^\n]*\n)+)func \(\w+ \*?\w+\) (\w+)\(", re.MULTILINE)


def result_type(source, start):
    """Returns the text between the parameters that begin at start and the body."""
    depth = 1
    while depth:
        depth += {"(": 1, ")": -1}.get(source[start], 0)
        start += 1
    return source[start : source.index("{\n", start)].strip()


found = []
for path in sorted(glob.glob("*/*.go")):
    if path.endswith((".gen.go", "_test.go")):
        continue
    with open(path, encoding="utf-8") as file:
        source = file.read()
    for match in FUNCTION.finditer(source):
        module = path.split("/")[0]
        if '// +cache="never"' not in match[1].splitlines() or (module, match[2]) in ALLOWED:
            continue
        if "*" in result_type(source, match.end()):
            line = source.count("\n", 0, match.end()) + 1
            found.append(f"{path}:{line}")
            print(f'::error file={path},line={line}::{match[2]} returns an object, use +cache="session"')

if found:
    sys.exit(1)
print('OK: no function that returns an object is marked +cache="never"')
