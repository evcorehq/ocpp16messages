# diagnosticsstatusnotification

```go
import "github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
```

Package diagnosticsstatusnotification implements the Open Charge Point Protocol
(OCPP) 1.6 DiagnosticsStatusNotification message for EV charging.

The request goes from the Charge Point to the Central System. It reports the
progress of a diagnostics upload.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification#hdr-Messages)

## Example

ExampleNewConf builds a DiagnosticsStatusNotification.conf message. It has no
fields.

```go
conf := diagnosticsstatusnotification.NewConf()

fmt.Printf("%+v\n", conf)
```

Output:

```text
{}
```

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.DiagnosticsStatus` | Status is status, DiagnosticsStatus, 1..1. Spec: "Required. This contains the status of the diagnostics upload." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification#Conf) | Conf is the OCPP 1.6 DiagnosticsStatusNotification.conf message, sent by the Central System to the Charge Point in response to a DiagnosticsStatusNotification.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification#NewConf) | NewConf returns the DiagnosticsStatusNotification.conf message. |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification#Req) | Req is the OCPP 1.6 DiagnosticsStatusNotification.req message, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification#NewReq) | NewReq returns the DiagnosticsStatusNotification.req message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of DiagnosticsStatus (it wraps types.ErrInvalidValue). |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification#ReqFields) | ReqFields holds the fields of a DiagnosticsStatusNotification.req message (section 6.17). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
