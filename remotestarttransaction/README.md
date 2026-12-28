# remotestarttransaction

```go
import "github.com/evcorehq/ocpp16messages/remotestarttransaction"
```

Package remotestarttransaction implements the Open Charge Point Protocol (OCPP)
1.6 RemoteStartTransaction message for EV charging.

The request goes from the Central System to the Charge Point. It asks the Charge
Point to start a transaction.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction#hdr-Handling_Rules)
- [Typical Use Cases](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction#hdr-Typical_Use_Cases)
- [Requirements for RemoteStartTransaction.req](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction#hdr-Requirements_for_RemoteStartTransaction_req)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction#hdr-Messages)

## Example

ExampleNewConf builds a RemoteStartTransaction.conf message with status
Accepted.

```go
conf, err := remotestarttransaction.NewConf(
    remotestarttransaction.ConfFields{
        Status: types.RemoteStartStopStatusAccepted,
    },
)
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
| `Status` | `types.RemoteStartStopStatus` | Status is status, RemoteStartStopStatus, 1..1. Spec: "Required. Status indicating whether Charge Point accepts the request to start a transaction." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConnectorId` | `*types.Integer` | ConnectorId is connectorId, integer, 0..1. Spec: "Optional. Number of the connector on which to start the transaction. connectorId SHALL be > 0" |
| `IdTag` | `types.IdToken` | IdTag is idTag, IdToken, 1..1. Spec: "Required. The identifier that Charge Point must use to start a transaction." |
| `ChargingProfile` | `*types.ChargingProfile` | ChargingProfile is chargingProfile, ChargingProfile, 0..1. Spec: "Optional. Charging Profile to be used by the Charge Point for the requested transaction. ChargingProfilePurpose MUST be set to TxProfile" |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction#Conf) | Conf is the OCPP 1.6 RemoteStartTransaction.conf message, sent by the Charge Point to the Central System in response to a RemoteStartTransaction.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction#NewConf) | NewConf returns the RemoteStartTransaction.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of RemoteStartStopStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction#ConfFields) | ConfFields holds the fields of a RemoteStartTransaction.conf message (section 6.34). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction#Req) | Req is the OCPP 1.6 RemoteStartTransaction.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction#NewReq) | NewReq returns the RemoteStartTransaction.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction#ReqFields) | ReqFields holds the fields of a RemoteStartTransaction.req message (section 6.33). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestarttransaction).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
