# authorize

```go
import "github.com/evcorehq/ocpp16messages/authorize"
```

Package authorize implements the Open Charge Point Protocol (OCPP) 1.6 Authorize
message for EV charging.

The request goes from the Charge Point to the Central System. It asks whether an
idTag may charge.

Authorization is required before a Charge Point may start or stop a charging
transaction. Energy shall only be supplied after successful authorization.

The Authorize.req message is used to validate an identifier (idTag) for
charging. When stopping a transaction, Authorize.req shall only be sent if the
identifier differs from the one used to start the transaction.

A Charge Point may authorize an idTag locally using the Local Authorization List
or Authorization Cache. If the idTag is not available locally, the Charge Point
shall send an Authorize.req to the Central System. If the idTag is found
locally, sending Authorize.req is optional.

The Central System shall respond to Authorize.req with an Authorize.conf
indicating whether the idTag is accepted or rejected. An accepted response must
include an authorization status and may include a parentIdTag.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/authorize#hdr-Messages)

## Example

ExampleNewConf builds an Authorize.conf message that accepts the idTag until the
given expiry date.

```go
expiryDate, err := types.NewDateTime("2025-12-31T23:59:59Z")
if err != nil {
    fmt.Println(err)

    return
}

idTagInfo, err := types.NewIdTagInfo(types.IdTagInfoFields{
    Status:      types.AuthorizationStatusAccepted,
    ExpiryDate:  &expiryDate,
    ParentIdTag: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

conf, err := authorize.NewConf(authorize.ConfFields{IdTagInfo: idTagInfo})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", conf.IdTagInfo().Status())
fmt.Println("expiryDate:", conf.IdTagInfo().ExpiryDate())
```

Output:

```text
status: Accepted
expiryDate: 2025-12-31T23:59:59Z
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `IdTagInfo` | `types.IdTagInfo` | IdTagInfo is idTagInfo, IdTagInfo, 1..1. Spec: "Required. This contains information about authorization status, expiry and parent id." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `IdTag` | `types.IdToken` | IdTag is idTag, IdToken, 1..1. Spec: "Required. This contains the identifier that needs to be authorized." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/authorize#Conf) | Conf is the OCPP 1.6 Authorize.conf message, sent by the Central System to the Charge Point in response to an Authorize.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/authorize#NewConf) | NewConf returns the Authorize.conf message with the given fields, or an error if idTagInfo was not built by types.NewIdTagInfo, such as the zero value types.IdTagInfo{}. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/authorize#ConfFields) | ConfFields holds the fields of an Authorize.conf message (section 6.2). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/authorize#Req) | Req is the OCPP 1.6 Authorize.req message, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/authorize#NewReq) | NewReq returns the Authorize.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/authorize#ReqFields) | ReqFields holds the fields of an Authorize.req message (section 6.1). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/authorize).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
