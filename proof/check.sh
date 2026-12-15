#!/bin/bash
set -euo pipefail
lake build
log=$(mktemp)
trap 'rm -f "$log"' EXIT
for mod in Core RunnerUp Packed; do
  lake env lean "SketchRank/$mod.lean" >> "$log"
done
cat "$log"
python3 - "$log" <<'PY'
import pathlib, re, sys
files = list(pathlib.Path("SketchRank").glob("*.lean"))
src = "\n".join(p.read_text() for p in files)
log = pathlib.Path(sys.argv[1]).read_text()
names = re.findall(r'^theorem (\w+)',src,re.M)
assert not re.search(r'\b(sorry|admit|axiom|unsafe|native_decide)\b',src)
assert sorted(names) == sorted(re.findall(r'^#print axioms (\w+)',src,re.M))
assert len(names) == len(log.strip().splitlines())
for line in log.splitlines():
    if 'does not depend on any axioms' in line:
        continue
    deps = re.search(r'depends on axioms: \[(.*)\]$',line)
    assert deps and set(deps[1].split(', ')) <= {'propext','Quot.sound','Classical.choice'}, line
print(len(names),'theorems audited')
PY
python3 tests/verify.py
