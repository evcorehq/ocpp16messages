# reset

```go
import "github.com/evcorehq/ocpp16messages/reset"
```

Package reset implements the Open Charge Point Protocol (OCPP) 1.6 Reset message
for EV charging.

The request goes from the Central System to the Charge Point. It restarts the
Charge Point, soft or hard.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#hdr-Handling_Rules)
- [Transaction Handling](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#hdr-Transaction_Handling)
- [Soft Reset](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#hdr-Soft_Reset)
- [Hard Reset](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#hdr-Hard_Reset)
- [Persistent States](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#hdr-Persistent_States)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#hdr-Messages)

## Example

ExampleNewConf builds a Reset.conf message with status Accepted.

```go
conf, err := reset.NewConf(reset.ConfFields{
    Status: types.ResetStatusAccepted,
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
| `Status` | `types.ResetStatus` | Status is status, ResetStatus, 1..1. Spec: "Required. This indicates whether the Charge Point is able to perform the reset." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Type` | `types.ResetType` | Type is type, ResetType, 1..1. Spec: "Required. This contains the type of reset that the Charge Point should perform." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#Conf) | Conf is the OCPP 1.6 Reset.conf message, sent by the Charge Point to the Central System in response to a Reset.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#NewConf) | NewConf returns the Reset.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of ResetStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#ConfFields) | ConfFields holds the fields of a Reset.conf message (section 6.40). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#Req) | Req is the OCPP 1.6 Reset.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#NewReq) | NewReq returns the Reset.req message with the given fields, or a \*types.ValidationError for the Field "type" if type is empty (it wraps types.ErrEmptyValue) or not a value of ResetType (it wraps types.ErrInvalidValue). |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset#ReqFields) | ReqFields holds the fields of a Reset.req message (section 6.39). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reset).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
