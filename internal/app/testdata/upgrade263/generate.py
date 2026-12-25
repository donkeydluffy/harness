"""Run with an offline CLI built at be6c638 using that revision's ciFixtureFlags."""
import gzip
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile

samples = {"revision": "be6c6387f8180eb0f62029a84dd053f50d362d2e", "files": {}, "projects": {}}
for ci in ("github", "gitlab"):
    for mode in ("go", "go,python", "product"):
        with tempfile.TemporaryDirectory() as tmp:
            subprocess.run(["git", "init", "-q", "-b", "main"], cwd=tmp, check=True)
            args = ["--mode", mode] if mode == "product" else ["--lang", mode]
            subprocess.run([sys.argv[1], "init", "--ci", ci, "--ci-version", "0.2.900",
                            "--agent", "claudecode,codex", *args], cwd=tmp, check=True)
            project = samples["projects"][ci + "/" + mode] = {}
            for p in sorted(Path(tmp).rglob("*")):
                rel = p.relative_to(tmp).as_posix()
                if not p.is_file() or rel.startswith(".git/") or rel == ".harness/events.jsonl":
                    continue
                b = p.read_bytes()
                assert tmp.encode() not in b
                key = hashlib.sha256(b).hexdigest()
                samples["files"][key] = b.decode()
                project[rel] = key
data = json.dumps(samples, ensure_ascii=False, sort_keys=True).encode()
Path(__file__).with_name("projects.json.gz").write_bytes(gzip.compress(data,mtime=0))
