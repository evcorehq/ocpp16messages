# remotestoptransaction

```go
import "github.com/evcorehq/ocpp16messages/remotestoptransaction"
```

Package remotestoptransaction implements the Open Charge Point Protocol (OCPP)
1.6 RemoteStopTransaction message for EV charging.

The request goes from the Central System to the Charge Point. It asks the Charge
Point to stop a transaction.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestoptransaction#hdr-Handling_Rules)
- [Typical Use Cases](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestoptransaction#hdr-Typical_Use_Cases)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestoptransaction#hdr-Messages)

## Example

ExampleNewConf builds a RemoteStopTransaction.conf message with status Accepted.

```go
conf, err := remotestoptransaction.NewConf(remotestoptransaction.ConfFields{
    Status: types.RemoteStartStopStatusAccepted,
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
| `Status` | `types.RemoteStartStopStatus` | Status is status, RemoteStartStopStatus, 1..1. Spec: "Required. Status indicating whether Charge Point accepts the request to stop a transaction." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `TransactionId` | `types.Integer` | TransactionId is transactionId, integer, 1..1. Spec: "Required. The identifier of the transaction which Charge Point is requested to stop." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestoptransaction#Conf) | Conf is the OCPP 1.6 RemoteStopTransaction.conf message, sent by the Charge Point to the Central System in response to a RemoteStopTransaction.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestoptransaction#NewConf) | NewConf returns the RemoteStopTransaction.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of RemoteStartStopStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestoptransaction#ConfFields) | ConfFields holds the fields of a RemoteStopTransaction.conf message (section 6.36). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestoptransaction#Req) | Req is the OCPP 1.6 RemoteStopTransaction.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestoptransaction#NewReq) | NewReq returns the RemoteStopTransaction.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestoptransaction#ReqFields) | ReqFields holds the fields of a RemoteStopTransaction.req message (section 6.35). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/remotestoptransaction).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
