# firmwarestatusnotification

```go
import "github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
```

Package firmwarestatusnotification implements the Open Charge Point Protocol
(OCPP) 1.6 FirmwareStatusNotification message for EV charging.

The request goes from the Charge Point to the Central System. It reports the
progress of a firmware update.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/firmwarestatusnotification#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/firmwarestatusnotification#hdr-Messages)

## Example

ExampleNewConf builds a FirmwareStatusNotification.conf message. It has no
fields.

```go
conf := firmwarestatusnotification.NewConf()

fmt.Printf("%+v\n", conf)
```

Output:

```text
{}
```

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.FirmwareStatus` | Status is status, FirmwareStatus, 1..1. Spec: "Required. This contains the progress status of the firmware installation." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/firmwarestatusnotification#Conf) | Conf is the OCPP 1.6 FirmwareStatusNotification.conf message, sent by the Central System to the Charge Point in response to a FirmwareStatusNotification.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/firmwarestatusnotification#NewConf) | NewConf returns the FirmwareStatusNotification.conf message. |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/firmwarestatusnotification#Req) | Req is the OCPP 1.6 FirmwareStatusNotification.req message, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/firmwarestatusnotification#NewReq) | NewReq returns the FirmwareStatusNotification.req message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of FirmwareStatus (it wraps types.ErrInvalidValue). |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/firmwarestatusnotification#ReqFields) | ReqFields holds the fields of a FirmwareStatusNotification.req message (section 6.19). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/firmwarestatusnotification).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
