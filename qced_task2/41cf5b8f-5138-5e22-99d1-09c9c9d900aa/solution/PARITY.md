# Wire parity of this gold against the Flask release

Compared status, headers (except `date`, `server`, `connection`) and body over 8,037 + 64 auth requests, through in-process test
clients on the fake driver (`qcfix-judge/scripts/diffcheck/`), not through uvicorn. Result: 13 + 12 requests still differ.

| Remaining difference | Requests |
|---|---|
| OPTIONS on a missing-slash URL has no `Allow`; `/redfish/v1//`; `/static/x` | 13 |
| Malformed `Authorization`: Flask lets the exception escape to the server; this gold answers a JSON 500 | 12 |

The measurement comes from the qcfix-judge round and was not repeated after this file was added.

The hidden recorded table (`recorded_wire.json`, 1,757 requests) was measured on the Flask release and then on this gold through the same harness; the 7 requests that differed are the `OPTIONS` row above and are left out of the table.
