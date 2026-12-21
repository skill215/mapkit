# SPDX-AI-Disclosure: ai-generated
# SPDX-AI-Model: GPT-6
# SPDX-AI-Provider: OpenAI
# SPDX-AI-Scope: Candidate inventory, v0.1.0 through v0.3.0 client compatibility and local or public Go consumer verification.
# SPDX-AI-Date: 2026-12-21

"""Verify a local candidate, public HEAD revision or release tag. Nothing is published."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import zipfile

MODULE = "github.com/skill215/mapkit"
# Consumer previews must not retarget publication of the reviewed release.
CANDIDATE = "v0.4.0"
VERSION = CANDIDATE + "-localtest"
RELEASE = "v0.4.0"
# Pin the actual release commit. A movable branch or regenerated API file
# cannot supply the clients used to prove backward compatibility.
BASELINES = {
    "v0.3.0": "6af07eec1a5f314fef53836341beadfded262b29",
    "v0.1.0": "c1eb336be0d189ce2a88d2170ca9219f3863db0a",
    "v0.2.0": "ec238d9a9eb2bc7ed2e989298c62ea3d25ecb3c9",
}
ROOT = Path(__file__).resolve().parents[1]
EXAMPLES = ("alert", "correlation", "failures", "forward", "hss", "ready", "report", "routing", "sigtran", "sms", "srism")
REQUIRED = {
    "docs/roadmap/v0.4.0.md", "docs/roadmap/v0.4.0-acceptance.md",
    "interop.go", "lookup.go", "internal/dialogue/lookup.go", "interop_example_test.go",
    "codec/lab_mo.go", "codec/lookup.go", "codec/lookup_parameters.go", "codec/lookup_test.go",
    "interop_test.go", "interop_ingress_test.go", "sigtran_interop_linux_test.go",
    "go.mod", "go.sum", ".go-version", "LICENSE", "README.md", "AI_DISCLOSURE.md",
    "CHANGELOG.md", ".github/workflows/ci.yml", ".gitignore", "scripts/check_candidate.py",
    "scripts/test_check_candidate.py", "examples/loopback/main_linux.go",
    "examples/hdpeer/main_linux.go", "examples/hdpeer/main_linux_test.go", "examples/hdpeer/README.md",
    *(f"docs/api-{version}.md" for version in BASELINES),
    "docs/roadmap/v0.3.0.md", "docs/roadmap/v0.3.0-acceptance.md", "docs/roadmap/v0.3.0-probes.md",
    "sigtran_association_linux.go", "sigtran_association_linux_test.go",
    "sigtran_ipsp_linux_test.go", "sigtran_ipsp_process_linux_test.go", "sigtran_ipsp_wire_linux_test.go",
    "sigtran_ipsp_scope_linux_test.go", "sigtran_ipsp_writesignal_linux_test.go", "sigtran_ipsp_hlrcs_linux_test.go",
    "sigtran_smsc_linux.go", "sigtran_smsc_linux_test.go", "sigtran_ipsp_smsc_linux_test.go",
    "docs/roadmap/k9-directional-rc.md", "sigtran_ipsp_contract_linux_test.go",
    "sigtran_ipsp_optin_linux_test.go", "sigtran_ipsp_consumer_linux_test.go", "sigtran_ipsp_partner_linux_test.go",
    "sigtran_bindings_linux.go", "sigtran_dispatch_linux.go", "docs/sigtran-bindings.md",
    "sigtran_shared_linux_test.go", "sigtran_shared_lifecycle_linux_test.go",
    "sigtran_shared_process_linux_test.go", "sigtran_shared_wire_linux_test.go",
    "sigtran_evidence_linux.go", "sigtran_evidence_linux_test.go",
    "sigtran_evidence_internal_linux_test.go", "docs/sigtran-evidence.md",
    "codec/srism_absent.go", "codec/srism_absent_test.go", "srism_absent_test.go",
    "srism_absent_ingress_test.go", "sigtran_srism_linux_test.go", "docs/srism-absent.md",
    *(f"codec/testdata/sri6-{prefix}{case}.hex" for prefix in ("", "continue-")
      for case in ("absent", "empty", "zero", "max", "dual", "imsi")),
    "docs/roadmap/k13-legacy-lookups.md", "internal/legacycheck/main.go",
    "internal/legacycheck/main_test.go", "codec/legacy_test.go", "legacy_ingress_test.go",
    *(f"codec/testdata/k13-{op}-{frame}.hex" for op in ("sri", "imsi")
      for frame in ("begin", "result", "unknown")),
    f"docs/api-{CANDIDATE}.md", "internal/apicheck/main.go", "internal/apicheck/main_test.go",
    "docs/release-readiness.md", "docs/validation.md", "docs/benchmarks.md",
    "docs/roadmap/v0.2.0.md", "docs/roadmap/v0.2.0-acceptance.md", "examples/correlation/main_test.go",
    "call_info_test.go", "call_info_internal_test.go", "docs/call-identity.md",
    "sigtran/forward_sm_test.go", "docs/forward-sm.md", "docs/usage.md",
    "codec/inspection.go", "codec/inspection_test.go", "diagnostics.go", "diagnostics_test.go",
    "diagnostics_internal_test.go", "docs/diagnostics.md",
    "sigtran_link_linux.go", "sigtran_lifecycle_linux.go", "sigtran_endpoint_linux.go",
    "sigtran_link_linux_test.go", "sigtran_endpoint_linux_test.go", "sigtran_process_linux_test.go",
    "sigtran_example_linux_test.go", "sigtran_matrix_linux_test.go", "sigtran_exchange_linux_test.go",
    "sigtran_fault_linux_test.go", "sigtran_retirement_linux_test.go",
    "sigtran_native_fault_linux_test.go", "sigtran_topology_linux_test.go",
    "docs/sigtran-endpoint.md", "docs/sigtran-ipsp.md",
    "node.go", "codec/procedure.go", "handler_test.go", "runtime_test.go", "sigtran_linux.go",
    *(f"examples/{name}/main.go" for name in EXAMPLES),
}


def output(*cmd):
    return subprocess.check_output(cmd, cwd=ROOT, text=True).strip("\n")


def preview():
    files = output("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
    for name in sorted(set(files.rstrip("\0").split("\0"))):
        path = ROOT / name
        if path.is_symlink() or not path.is_file() or path.resolve() != path:
            raise SystemExit(f"Expected a regular source file: {name!r}")
        yield name, path.read_bytes()


def clean_revision():
    if output("git", "status", "--porcelain", "--untracked-files=all"):
        raise SystemExit("Use a clean checkout or select --worktree for a local preview.")
    # Resolve HEAD once. Never reopen checkout files after the clean check.
    git = ("git", "--no-replace-objects")
    revision = output(*git, "rev-parse", "--verify", "HEAD^{commit}")
    print(f"Source commit: {revision}", flush=True)
    return revision


def committed(revision):
    git = ("git", "--no-replace-objects")
    tree = output(*git, "ls-tree", "-rz", "--full-tree", revision)
    for entry in tree.split("\0")[:-1]:
        meta, name = entry.split("\t", 1)
        mode, kind, oid = meta.split()
        if kind != "blob" or mode not in {"100644", "100755"}:
            raise SystemExit(f"Expected a regular source file: {name!r}")
        yield name, subprocess.check_output([*git, "cat-file", "blob", oid], cwd=ROOT)


def inventory(worktree, revision=None):
    snapshot = dict(preview() if worktree else committed(revision or clean_revision()))
    if missing := REQUIRED.difference(snapshot):
        raise SystemExit(f"Missing release inputs: {sorted(missing)}")
    with tempfile.TemporaryDirectory() as directory:
        modfile = Path(directory) / "go.mod"
        modfile.write_bytes(snapshot["go.mod"])
        mod = json.loads(output("go", "mod", "edit", "-json", str(modfile)))
    if mod["Module"]["Path"] != MODULE or mod.get("Replace"):
        raise SystemExit("Unexpected module path or replacement directive")
    version = snapshot[".go-version"].decode().strip()
    if mod["Go"] != version or output("go", "env", "GOVERSION") != "go" + version:
        raise SystemExit("Use the toolchain pinned in .go-version and go.mod")
    for name, data in snapshot.items():
        path = ROOT / name
        if name not in REQUIRED and path.suffix not in {".md", ".go", ".hex"}:
            raise SystemExit(f"Review unexpected file: {name!r}")
        if path.suffix == ".hex":
            if path.parent not in {ROOT / "codec/testdata", ROOT / "sigtran/testdata"}:
                raise SystemExit(f"Review unexpected fixture: {name!r}")
            if not bytes.fromhex(data.decode("ascii")):
                raise SystemExit(f"Empty fixture: {name}")
        if path.suffix in {".go", ".md", ".py", ".yml"} and name != "AI_DISCLOSURE.md":
            header = data.decode()[:512]
            for field in ("Disclosure", "Model", "Provider", "Scope", "Date"):
                if f"SPDX-AI-{field}:" not in header:
                    raise SystemExit(f"Missing disclosure field {field} in {name}")
    return snapshot


def inventory_digest(snapshot):
    digest = hashlib.sha256()
    for name, data in sorted(snapshot.items()):
        digest.update(name.encode() + b"\0" + hashlib.sha256(data).digest())
    return digest.hexdigest()


def package(proxy, snapshot):
    target = proxy / MODULE / "@v"
    target.mkdir(parents=True)
    (target / "list").write_text(VERSION + "\n")
    info = {"Version": VERSION, "Time": "2000-01-01T00:00:00Z"}
    (target / f"{VERSION}.info").write_text(json.dumps(info))
    (target / f"{VERSION}.mod").write_bytes(snapshot["go.mod"])
    with zipfile.ZipFile(target / f"{VERSION}.zip", "w", zipfile.ZIP_DEFLATED) as archive:
        for name, data in sorted(snapshot.items()):
            archive.writestr(f"{MODULE}@{VERSION}/{name}", data)


def verify_download(source, snapshot):
    files = {p.relative_to(source).as_posix() for p in source.rglob("*") if p.is_file()}
    if files != snapshot.keys():
        raise SystemExit(f"Module file set differs: {sorted(files ^ snapshot.keys())}")
    for name, data in snapshot.items():
        if (source / name).read_bytes() != data:
            raise SystemExit(f"Module contents differ: {name!r}")
    print(f"Verified {len(files)} module files against the inventory.", flush=True)


def release_version(revision):
    commit = output("git", "--no-replace-objects", "rev-parse", "--verify",
                    f"refs/tags/{RELEASE}^{{commit}}")
    if commit != revision:
        raise SystemExit(f"{RELEASE} does not identify the checked-out commit")
    main = output("git", "--no-replace-objects", "rev-parse", "--verify",
                  "refs/remotes/origin/main^{commit}")
    if main != revision:
        raise SystemExit("origin/main does not identify the checked-out release commit")
    return RELEASE


def previous_release(snapshot, version):
    commit = BASELINES[version]
    api = f"docs/api-{version}.md"
    try:
        released = dict(committed(commit))
    except subprocess.CalledProcessError as error:
        raise SystemExit(f"Need {version} commit {commit} in local history for compatibility checks") from error
    if released[api] != snapshot[api]:
        raise SystemExit(f"The {version} API inventory differs from the release")
    return released


def write_clients(directory, snapshot):
    """Install unmodified external tests, fixtures and examples, never library code."""
    packages = {".": "mapkit", "codec": "codec", "sms": "sms", "sigtran": "sigtran"}
    tests = 0
    for name, data in snapshot.items():
        path = Path(name)
        package_name = packages.get(str(path.parent))
        external = package_name and name.endswith("_test.go") and (
            f"package {package_name}_test".encode() in data.splitlines())
        example = name.startswith("examples/") and name.endswith(".go")
        fixture = str(path.parent) in {"codec/testdata", "sigtran/testdata"} and path.suffix == ".hex"
        if external:
            tests += 1
        elif not (example or fixture):
            continue
        target = directory / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data)
    if not tests:
        raise SystemExit("Missing external client tests")
    print(f"Installed {tests} external test files in {directory.name}", flush=True)


def export_loopback(go, tmp, target):
    """Compile the external root tests. Execution belongs in an isolated guest."""
    binary = tmp / "consumer.test"
    go("test", "-mod=readonly", "-race", "-tags", "mapkit_sctp", "-c", "-o", str(binary), ".")
    with binary.open("rb") as source, target.open("xb") as dest:
        shutil.copyfileobj(source, dest)
        os.fchmod(dest.fileno(), 0o700)
    print(f"External test binary for isolated Linux: {target}", flush=True)


def consume(tmp, snapshot, revision=None, release=False, loopback_binary=None):
    released = {v.replace(".", ""): previous_release(snapshot, v) for v in BASELINES}
    label = "Public candidate" if revision else "Local candidate"
    print(f"{label}: {len(snapshot)} files, inventory SHA-256 {inventory_digest(snapshot)}", flush=True)
    env = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local", GOFLAGS="",
               GOMODCACHE=str(tmp / "cache"), GONOPROXY="none", MAPKIT_SCTP_LOOPBACK="0")
    if revision:
        env.update(GOPROXY="https://proxy.golang.org,direct", GOSUMDB="sum.golang.org",
                   GONOSUMDB="none", GOVCS="github.com:git,*:off")
    else:
        # Only the synthetic version is exempt from the checksum database.
        cached = Path(output("go", "env", "GOMODCACHE")) / "cache/download"
        proxy = tmp / "proxy"
        package(proxy, snapshot)
        env.update(GOPROXY=f"{proxy.as_uri()},{cached.as_uri()}", GONOSUMDB=MODULE, GOVCS="*:off")
    demo = tmp / "consumer"
    demo.mkdir()

    def go(*args, capture=False):
        result = subprocess.run(["go", *args], cwd=demo, env=env, check=True,
                                text=True, stdout=subprocess.PIPE if capture else None)
        return result.stdout

    go("mod", "init", "example.org/mapkit-consumer")
    version = VERSION
    if release:
        version = release_version(revision)
    elif revision:
        resolved = json.loads(go("list", "-m", "-json", f"{MODULE}@{revision}", capture=True))
        version = resolved["Version"]
        origin = resolved.get("Origin", {}).get("Hash")
        if origin and origin != revision:
            raise SystemExit("Resolved a different public commit")
        print(f"Public revision {revision} resolved to {version}", flush=True)
    go("mod", "edit", f"-require={MODULE}@{version}")
    (demo / "go.sum").write_bytes(snapshot["go.sum"])
    go("mod", "download", MODULE)
    selected = json.loads(go("list", "-m", "-json", MODULE, capture=True))
    if selected["Version"] != version or "Replace" in selected:
        raise SystemExit("Unexpected mapkit selection")
    source = Path(selected["Dir"])
    verify_download(source, snapshot)
    # All sets of clients import exactly the same downloaded version.
    write_clients(demo, snapshot)
    for name, clients in released.items():
        write_clients(demo / name, clients)
    go("mod", "tidy")
    go("mod", "verify")
    modules = go("list", "-m", "-json", "all", capture=True)
    if '"Replace":' in modules:
        raise SystemExit("Unexpected replacement in consumer module graph")
    graph = go("mod", "graph", capture=True)
    print(f"Module graph SHA-256 {hashlib.sha256(graph.encode()).hexdigest()}", flush=True)
    print(graph, flush=True)
    selected = json.loads(go("list", "-m", "-json", MODULE, capture=True))
    if selected["Version"] != version or "Replace" in selected:
        raise SystemExit("Module selection changed after tidy")
    print(f"{MODULE} {version} {selected['Sum']}", flush=True)
    print(f"{MODULE} {version}/go.mod {selected['GoModSum']}", flush=True)
    go("test", "-mod=readonly", "-race", "-count=1", "-timeout=90s", "./...")
    # Compile tagged examples and run all socket-free tagged contracts.
    go("test", "-mod=readonly", "-race", "-tags", "mapkit_sctp", "-count=1",
       "-skip=^TestSIGTRANLoopback", "-timeout=90s", "./...")
    for example in sorted((demo / "examples").iterdir()):
        if (example / "main.go").is_file():
            go("run", "-mod=readonly", "-race", f"./examples/{example.name}")
    for name in ("examples", *(f"{v}/examples" for v in released)):
        go("build", "-mod=readonly", "-race", "-tags", "mapkit_sctp", "-o", str(tmp / "loopback"),
           f"./{name}/loopback")
    go("list", "-m", MODULE)
    if loopback_binary is not None:
        export_loopback(go, tmp, loopback_binary)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--worktree", action="store_true", help="include non-ignored untracked files")
    mode.add_argument("--public", action="store_true", help="fetch clean HEAD by SHA from public Go services")
    mode.add_argument("--release", action="store_true", help=f"verify the public {RELEASE} module against tagged HEAD")
    parser.add_argument("--loopback-binary", type=Path, metavar="NEW_FILE",
                        help="compile external race tests for a separate Linux SCTP guest")
    args = parser.parse_args()
    if args.loopback_binary is not None and output("go", "env", "GOOS") != "linux":
        parser.error("--loopback-binary requires a Linux build")
    os.environ.update(GOWORK="off", GOTOOLCHAIN="local")
    revision = None if args.worktree else clean_revision()
    snapshot = inventory(args.worktree, revision)
    with tempfile.TemporaryDirectory(prefix="mapkit-check-") as directory:
        consume(Path(directory), snapshot, revision if args.public or args.release else None,
                args.release, args.loopback_binary)


if __name__ == "__main__":
    main()
