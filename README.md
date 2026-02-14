# bus_lib

A small, type-safe in-process bus for Go:

- Commands and Queries
- Global middleware (recovery, timeout, logging, tracing, metrics)
- Immutable runtime bus (safe for concurrent dispatch)
- Response type enforcement (prevents mismatched mappings)

Your application defines its own messages (commands/queries) and DTOs.
This library provides the bus infrastructure only.

---

## Install

```bash
go get github.com/victorotene80/bus_lib
