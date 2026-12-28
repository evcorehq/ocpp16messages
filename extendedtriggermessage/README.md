# extendedtriggermessage

```go
import "github.com/evcorehq/ocpp16messages/extendedtriggermessage"
```

Package extendedtriggermessage implements the ExtendedTriggerMessage messages of
the OCPP 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.

The request goes from the Central System to the Charge Point. It asks the Charge
Point to send a message now, security messages included.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/extendedtriggermessage#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/extendedtriggermessage#hdr-Messages)

## Example

ExampleNewConf builds a ExtendedTriggerMessage.conf message (Security Whitepaper
section 5.6) with its required fields.

```go
msg, err := extendedtriggermessage.NewConf(
    extendedtriggermessage.ConfFields{
        Status: types.TriggerMessageStatusEnumTypeAccepted,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", msg.Status())
```

Output:

```text
status: Accepted
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.TriggerMessageStatusEnumType` | Status is status, TriggerMessageStatusEnumType, 1..1. Spec: "Required. Indicates whether the Charge Point will send the requested notification or not." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestedMessage` | `types.MessageTriggerEnumType` | RequestedMessage is requestedMessage, MessageTriggerEnumType, 1..1. Spec: "Required. Type of the message to be triggered." |
| `ConnectorId` | `*types.Integer` | ConnectorId is connectorId, integer connectorId > 0, 0..1. Spec: "Optional. Only filled in when request applies to a specific connector." Set it to nil to leave the field absent. |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/extendedtriggermessage#Conf) | Conf is the ExtendedTriggerMessage.conf message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System in response to a ExtendedTriggerMessage.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/extendedtriggermessage#NewConf) | NewConf returns the ExtendedTriggerMessage.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/extendedtriggermessage#ConfFields) | ConfFields holds the fields of a ExtendedTriggerMessage.conf message (Security Whitepaper section 5.6). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/extendedtriggermessage#Req) | Req is the ExtendedTriggerMessage.req message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/extendedtriggermessage#NewReq) | NewReq returns the ExtendedTriggerMessage.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/extendedtriggermessage#ReqFields) | ReqFields holds the fields of a ExtendedTriggerMessage.req message (Security Whitepaper section 5.5). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/extendedtriggermessage).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
