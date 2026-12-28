# unlockconnector

```go
import "github.com/evcorehq/ocpp16messages/unlockconnector"
```

Package unlockconnector implements the Open Charge Point Protocol (OCPP) 1.6
UnlockConnector message for EV charging.

The request goes from the Central System to the Charge Point. It unlocks a
connector.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#hdr-Handling_Rules)
- [Purpose](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#hdr-Purpose)
- [Charge Point Behavior](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#hdr-Charge_Point_Behavior)
- [Notes](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#hdr-Notes)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#hdr-Messages)

## Example

ExampleNewConf builds an UnlockConnector.conf message with status Unlocked.

```go
conf, err := unlockconnector.NewConf(unlockconnector.ConfFields{
    Status: types.UnlockStatusUnlocked,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", conf.Status())
```

Output:

```text
status: Unlocked
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.UnlockStatus` | Status is status, UnlockStatus, 1..1. Spec: "Required. This indicates whether the Charge Point has unlocked the connector." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConnectorId` | `types.Integer` | ConnectorId is connectorId, integer connectorId > 0, 1..1. Spec: "Required. This contains the identifier of the connector to be unlocked." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#Conf) | Conf is the OCPP 1.6 UnlockConnector.conf message, sent by the Charge Point to the Central System in response to an UnlockConnector.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#NewConf) | NewConf returns the UnlockConnector.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of UnlockStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#ConfFields) | ConfFields holds the fields of an UnlockConnector.conf message (section 6.54). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#Req) | Req is the OCPP 1.6 UnlockConnector.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#NewReq) | NewReq returns the UnlockConnector.req message with the given fields, or a \*types.ValidationError for the Field "connectorId" that wraps types.ErrInvalidValue if connectorId is 0 or less (rule "integer connectorId > 0"). |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector#ReqFields) | ReqFields holds the fields of an UnlockConnector.req message (section 6.53). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/unlockconnector).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
