# Format version 0.3

## Why

`intentions/0.3` (nodelogicau/intentions#47 and #49) computes the occurrences of a recurring intention instead of writing each one, and files every object by the month its id was minted in. This binary implements it: [#33](https://github.com/nodelogicau/intentions-cli/issues/33).

In the workspace that prompted it, 461 of 569 intentions were generated instances and 405 of those had never been touched.

## What Changes

- **BREAKING** `init` writes `intentions/0.3`. 0.1 and 0.2 workspaces are read and written under their own rules until migrated.
- Occurrences are computed on read, named by an address `<recurring id>@<date>`, and written as instances by the first act on them.
- New `occurrences` verb, MCP tool and REST view. `generate` is refused under 0.3.
- Objects are filed at `<type>/<YYYY-MM>/<id>.yaml`. Misplaced files are reported, still read, and moved by `migrate`.
- `migrate` goes to 0.3, from 0.1 in one act, with opt-in `--prune`.
- **Fix, every format:** a cadence with a start is expanded from that start. It was restarted at the horizon, so `INTERVAL=2` gave different weeks depending on the day it was asked.

## Capabilities

### New Capabilities
- `occurrences`: computed occurrences, their addresses, the acts that write them, and the verb that lists them.

### Modified Capabilities
- `generation`, `resolution`, `validation`, `object-format`, `projection-version`, `index`, `workspace`, `window-bounds`, `cli-interface`, `mcp-server`, `rest-api`, `skill-distribution`.

## Impact

A binary older than this refuses a 0.3 workspace by name, so every binary that shares a workspace is upgraded before it is migrated.
