# TLA+ model of spec Section 1

`GatewayRetry.tla` models Section 1 (output integrity) of [`docs/spec.md`](../../docs/spec.md): one request for N tokens, upstream attempts that can fail at any point, and a gateway retry policy. TLC checks every reachable state.

| Config | Policy | Expected |
| --- | --- | --- |
| `commit.cfg` | retry only before the commit point | no error |
| `resume.cfg` | retry from the first position the client lacks | no error |
| `naive.cfg` | retry from position 0 | `NoDuplicateOrGap` violated |
| `silent.cfg` | report success after a failure past the commit point | `NoSilentLoss` violated |

All configs use N = 3 tokens and at most 3 attempts.

## Run

Needs Java. The script downloads `tla2tools.jar` (TLA+ tools v1.8.0) on first run.

```sh
./check.sh
```
