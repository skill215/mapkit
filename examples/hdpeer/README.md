<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Reproduction and limits of the independent IPSP management client.
SPDX-AI-Date: 2026-12-19
-->

# Single-peer IPSP management check

This Linux example opens one listener with [mapkit](../../docs/sigtran-ipsp.md).
The remote endpoint initiates SCTP. The listener initiates ASPUP and
Loadshare ASPAC. Both procedure lists are explicitly empty. The point
code and SSN placeholders satisfy configuration validation and grant
no MAP permissions.

**Activation can make a remote route available.** Use only an authorized
test pair on an isolated kernel. Before starting, exclude live traffic
and other clients, allow just that peer at the network boundary and block
M3UA DATA in both directions. A private IP and the command flag cannot
enforce those conditions. Keep site values outside the source tree.

## Build a standalone consumer

From the repository root, with the pinned Go version and a populated
module cache, create a private preview. The module version below is a
local placeholder for the development tree. The tree must pass the
[candidate inventory](../../scripts/check_candidate.py).

```sh
set -eu
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0
work=$(mktemp -d)
export work
python3 -B - <<'PY'
import os, pathlib, sys
sys.path.insert(0, 'scripts')
import check_candidate as c
snapshot = c.inventory(True)
print(c.inventory_digest(snapshot))
c.package(pathlib.Path(os.environ['work']) / 'proxy', snapshot)
PY
mkdir "$work/client"
cp examples/hdpeer/main_linux.go go.sum "$work/client/"
cache=$(go env GOMODCACHE)
export GOPROXY="file://$work/proxy,file://$cache/cache/download"
export GOMODCACHE="$work/cache" GONOPROXY=none GOVCS='*:off'
export GONOSUMDB=github.com/skill215/mapkit
cd "$work/client"
go mod init example.org/hdqualification
go mod edit -require=github.com/skill215/mapkit@v0.0.0-localtest
go mod tidy
go mod verify
go list -m -mod=readonly all > "$work/graph"
go build -mod=readonly -trimpath -tags mapkit_sctp -ldflags='-s -w' -o "$work/hdpeer" .
go version -m "$work/hdpeer"
sha256sum "$work/hdpeer" "$work/graph"
```

## Run once

Inspect the graph for the exact preview and no replacements. Transfer
only the verified executable to the isolated client. A synthetic JSON
example follows. RC is required. An omitted NA means absent and zero
means present zero. Supply distinct private IPv4 endpoints with explicit
ports and distinct 14-bit point codes.

```json
{"Local":"10.0.0.1:2905","Remote":"10.0.0.2:2905","LocalPC":11,"RemotePC":22,"NI":2,"RC":0,"NA":8}
```

On that isolated kernel, run `./hdpeer -isolated-peer < private-profile.json`.
The setup deadline is 45 seconds. After `WaitReady`, the example checks
the permission masks, observes the link for 25 seconds and closes it.
Compare the control messages and route states on both sides, then verify
retirement and restoration. The listener makes no application retry.
The remote SCTP client may reconnect during shutdown.

A ready state proves local management readiness only. Check actual DATA
RC and NA separately before qualifying the service. See the
[field result and synthetic MO/MT controls](../../docs/validation.md#independent-hd-management).
