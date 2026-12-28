# clearcache

```go
import "github.com/evcorehq/ocpp16messages/clearcache"
```

Package clearcache implements the Open Charge Point Protocol (OCPP) 1.6
ClearCache message for EV charging.

The request goes from the Central System to the Charge Point. It empties the
Authorization Cache.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearcache#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearcache#hdr-Messages)

## Example

ExampleNewConf builds a ClearCache.conf message with status Accepted.

```go
conf, err := clearcache.NewConf(clearcache.ConfFields{
    Status: types.ClearCacheStatusAccepted,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", conf.Status())
```

Output:

```text
status: Accepted
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.ClearCacheStatus` | Status is status, ClearCacheStatus, 1..1. Spec: "Required. Accepted if the Charge Point has executed the request, otherwise rejected." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearcache#Conf) | Conf is the OCPP 1.6 ClearCache.conf message, sent by the Charge Point to the Central System in response to a ClearCache.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearcache#NewConf) | NewConf returns the ClearCache.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of ClearCacheStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearcache#ConfFields) | ConfFields holds the fields of a ClearCache.conf message (section 6.12). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearcache#Req) | Req is the OCPP 1.6 ClearCache.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearcache#NewReq) | NewReq returns the ClearCache.req message. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearcache).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
