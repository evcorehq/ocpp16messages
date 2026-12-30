# triggermessage

```go
import "github.com/evcorehq/ocpp16messages/triggermessage"
```

Package triggermessage implements the Open Charge Point Protocol (OCPP) 1.6
TriggerMessage message for EV charging.

The request goes from the Central System to the Charge Point. It asks the Charge
Point to send a message now.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#hdr-Handling_Rules)
- [ConnectorId Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#hdr-ConnectorId_Rules)
- [Charge Point Response](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#hdr-Charge_Point_Response)
- [Message Sending Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#hdr-Message_Sending_Rules)
- [Exclusions](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#hdr-Exclusions)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#hdr-Messages)

## Example

ExampleNewConf builds a TriggerMessage.conf message with status Accepted.

```go
conf, err := triggermessage.NewConf(triggermessage.ConfFields{
    Status: types.TriggerMessageStatusAccepted,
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
| `Status` | `types.TriggerMessageStatus` | Status is status, TriggerMessageStatus, 1..1. Spec: "Required. Indicates whether the Charge Point will send the requested notification or not." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestedMessage` | `types.MessageTrigger` | RequestedMessage is requestedMessage, MessageTrigger, 1..1. Spec: "Required." |
| `ConnectorId` | `*types.Integer` | ConnectorId is connectorId, integer connectorId > 0, 0..1. Spec: "Optional. Only filled in when request applies to a specific connector." It can also be 0 for a StatusNotification: "a request for a statusNotification for connectorId 0 is a request for the status of the Charge Point" (section 5.17). |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#Conf) | Conf is the OCPP 1.6 TriggerMessage.conf message, sent by the Charge Point to the Central System in response to a TriggerMessage.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#NewConf) | NewConf returns the TriggerMessage.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of TriggerMessageStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#ConfFields) | ConfFields holds the fields of a TriggerMessage.conf message (section 6.52). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#Req) | Req is the OCPP 1.6 TriggerMessage.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#NewReq) | NewReq returns the TriggerMessage.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage#ReqFields) | ReqFields holds the fields of a TriggerMessage.req message (section 6.51). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/triggermessage).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
