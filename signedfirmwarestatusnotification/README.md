# signedfirmwarestatusnotification

```go
import "github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification"
```

Package signedfirmwarestatusnotification implements the
SignedFirmwareStatusNotification messages of the OCPP 1.6 Security Whitepaper,
"Improved security for OCPP 1.6-J", Edition 4.

The request goes from the Charge Point to the Central System. It reports the
progress of a signed firmware update.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification#hdr-Messages)

## Example

ExampleNewConf builds a SignedFirmwareStatusNotification.conf message. It has no
fields.

```go
msg := signedfirmwarestatusnotification.NewConf()

fmt.Printf("%+v\n", msg)
```

Output:

```text
{}
```

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.FirmwareStatusEnumType` | Status is status, FirmwareStatusEnumType, 1..1. Spec: "Required. This contains the progress status of the firmware installation." |
| `RequestId` | `*types.Integer` | RequestId is requestId, integer, 0..1. Spec: "Optional. The request id that was provided in the SignedUpdateFirmware.req that started this firmware update. This field is mandatory, unless the message was triggered by a TriggerMessage.req or the ExtendedTriggerMessage.req AND there is no firmware update ongoing." Set it to nil to leave the field absent. |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification#Conf) | Conf is the SignedFirmwareStatusNotification.conf message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point in response to a SignedFirmwareStatusNotification.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification#NewConf) | NewConf returns the SignedFirmwareStatusNotification.conf message. |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification#Req) | Req is the SignedFirmwareStatusNotification.req message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification#NewReq) | NewReq returns the SignedFirmwareStatusNotification.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification#ReqFields) | ReqFields holds the fields of a SignedFirmwareStatusNotification.req message (Security Whitepaper section 5.19). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedfirmwarestatusnotification).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
