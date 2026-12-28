# clone

```go
import "github.com/evcorehq/ocpp16messages/internal/clone"
```

Only this module can import this package.

Package clone holds the helpers that the message packages use to keep a message
immutable: a message never shares memory with the fields the caller passed in,
or with a value that an accessor returns.

It is internal, so it is not part of the public API.

## Reference

| Name | What it is |
| --- | --- |
| [`Pointer`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/clone#Pointer) | Pointer returns a pointer to a copy of \*value, or nil when value is nil. |
| [`Slice`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/clone#Slice) | Slice returns a copy of values, or nil when values is nil. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/clone).
This package is part of [`ocpp16messages`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
