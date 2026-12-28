# starttransaction

```go
import "github.com/evcorehq/ocpp16messages/starttransaction"
```

Package starttransaction implements the Open Charge Point Protocol (OCPP) 1.6
StartTransaction message for EV charging.

The request goes from the Charge Point to the Central System. It reports the
start of a transaction, and asks for its transactionId.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#hdr-Handling_Rules)
- [Central System Responsibilities](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#hdr-Central_System_Responsibilities)
- [Charge Point Responsibilities](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#hdr-Charge_Point_Responsibilities)
- [Notes](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#hdr-Notes)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#hdr-Messages)

## Example

ExampleNewConf builds a StartTransaction.conf message that accepts the
transaction and gives it the id 42.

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

const id = 42

transactionId, err := types.NewInteger(id)
if err != nil {
    fmt.Println(err)

    return
}

conf, err := starttransaction.NewConf(starttransaction.ConfFields{
    IdTagInfo:     idTagInfo,
    TransactionId: transactionId,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", conf.IdTagInfo().Status())
fmt.Println("transactionId:", conf.TransactionId())
```

Output:

```text
status: Accepted
transactionId: 42
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `IdTagInfo` | `types.IdTagInfo` | IdTagInfo is idTagInfo, IdTagInfo, 1..1. Spec: "Required. This contains information about authorization status, expiry and parent id." |
| `TransactionId` | `types.Integer` | TransactionId is transactionId, integer, 1..1. Spec: "Required. This contains the transaction id supplied by the Central System. It is RECOMMENDED to use unique positive numbers for transactionIds. Negative numbers and zero (0) are possible, but don't have any special meaning to the Charge Point (they don't mean the transaction is rejected or something like that.) Note that the Charge Point might use transactionId = -1 in transaction related message when the Charge Point was not able to successfully deliver the StartTransaction.req." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConnectorId` | `types.Integer` | ConnectorId is connectorId, integer connectorId > 0, 1..1. Spec: "Required. This identifies which connector of the Charge Point is used." |
| `IdTag` | `types.IdToken` | IdTag is idTag, IdToken, 1..1. Spec: "Required. This contains the identifier for which a transaction has to be started." |
| `MeterStart` | `types.Integer` | MeterStart is meterStart, integer, 1..1. Spec: "Required. This contains the meter value in Wh for the connector at start of the transaction." |
| `ReservationId` | `*types.Integer` | ReservationId is reservationId, integer, 0..1. Spec: "Optional. This contains the id of the reservation that terminates as a result of this transaction." |
| `Timestamp` | `types.DateTime` | Timestamp is timestamp, dateTime, 1..1. Spec: "Required. This contains the date and time on which the transaction is started." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#Conf) | Conf is the OCPP 1.6 StartTransaction.conf message, sent by the Central System to the Charge Point in response to a StartTransaction.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#NewConf) | NewConf returns the StartTransaction.conf message with the given fields, or an error if idTagInfo was not built by types.NewIdTagInfo, such as the zero value types.IdTagInfo{}. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#ConfFields) | ConfFields holds the fields of a StartTransaction.conf message (section 6.46). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#Req) | Req is the OCPP 1.6 StartTransaction.req message, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#NewReq) | NewReq returns the StartTransaction.req message with the given fields, or a \*types.ValidationError for the Field "connectorId" that wraps types.ErrInvalidValue if connectorId is 0 or less (rule "integer connectorId > 0"). |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction#ReqFields) | ReqFields holds the fields of a StartTransaction.req message (section 6.45). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/starttransaction).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
