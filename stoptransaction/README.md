# stoptransaction

```go
import "github.com/evcorehq/ocpp16messages/stoptransaction"
```

Package stoptransaction implements the Open Charge Point Protocol (OCPP) 1.6
StopTransaction message for EV charging.

The request goes from the Charge Point to the Central System. It reports the end
of a transaction.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#hdr-Handling_Rules)
- [Central System Notes](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#hdr-Central_System_Notes)
- [Charge Point Behavior](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#hdr-Charge_Point_Behavior)
- [Cable Disconnection Behavior](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#hdr-Cable_Disconnection_Behavior)
- [Cache Updates](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#hdr-Cache_Updates)
- [Notes](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#hdr-Notes)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#hdr-Messages)

## Example

ExampleNewConf builds a StopTransaction.conf message with an idTagInfo.

```go
idTagInfo, err := types.NewIdTagInfo(types.IdTagInfoFields{
    Status:      types.AuthorizationStatusAccepted,
    ExpiryDate:  nil,
    ParentIdTag: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

conf, err := stoptransaction.NewConf(stoptransaction.ConfFields{
    IdTagInfo: &idTagInfo,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", conf.IdTagInfo().Status())
```

Output:

```text
status: Accepted
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `IdTagInfo` | `*types.IdTagInfo` | IdTagInfo is idTagInfo, IdTagInfo, 0..1. Spec: "Optional. This contains information about authorization status, expiry and parent id. It is optional, because a transaction may have been stopped without an identifier." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `IdTag` | `*types.IdToken` | IdTag is idTag, IdToken, 0..1. Spec: "Optional. This contains the identifier which requested to stop the charging. It is optional because a Charge Point may terminate charging without the presence of an idTag, e.g. in case of a reset. A Charge Point SHALL send the idTag if known." |
| `MeterStop` | `types.Integer` | MeterStop is meterStop, integer, 1..1. Spec: "Required. This contains the meter value in Wh for the connector at end of the transaction." |
| `Timestamp` | `types.DateTime` | Timestamp is timestamp, dateTime, 1..1. Spec: "Required. This contains the date and time on which the transaction is stopped." |
| `TransactionId` | `types.Integer` | TransactionId is transactionId, integer, 1..1. Spec: "Required. This contains the transaction-id as received by the StartTransaction.conf." |
| `Reason` | `*types.Reason` | Reason is reason, Reason, 0..1. Spec: "Optional. This contains the reason why the transaction was stopped. MAY only be omitted when the Reason is "Local"." |
| `TransactionData` | `[]types.MeterValue` | TransactionData is transactionData, MeterValue, 0..\*. Spec: "Optional. This contains transaction usage details relevant for billing purposes." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#Conf) | Conf is the OCPP 1.6 StopTransaction.conf message, sent by the Central System to the Charge Point in response to a StopTransaction.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#NewConf) | NewConf returns the StopTransaction.conf message with the given fields, or an error if idTagInfo is not nil and was not built by types.NewIdTagInfo, such as a pointer to the zero value types.IdTagInfo{}. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#ConfFields) | ConfFields holds the fields of a StopTransaction.conf message (section 6.50). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#Req) | Req is the OCPP 1.6 StopTransaction.req message, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#NewReq) | NewReq returns the StopTransaction.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction#ReqFields) | ReqFields holds the fields of a StopTransaction.req message (section 6.49). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/stoptransaction).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
