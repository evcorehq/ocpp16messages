# logstatusnotification

```go
import "github.com/evcorehq/ocpp16messages/logstatusnotification"
```

Package logstatusnotification implements the LogStatusNotification messages of
the OCPP 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.

The request goes from the Charge Point to the Central System. It reports the
progress of a log upload.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/logstatusnotification#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/logstatusnotification#hdr-Messages)

## Example

ExampleNewConf builds a LogStatusNotification.conf message. It has no fields.

```go
msg := logstatusnotification.NewConf()

fmt.Printf("%+v\n", msg)
```

Output:

```text
{}
```

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.UploadLogStatusEnumType` | Status is status, UploadLogStatusEnumType, 1..1. Spec: "Required. This contains the status of the log upload." |
| `RequestId` | `*types.Integer` | RequestId is requestId, integer, 0..1. Spec: "Optional. The request id that was provided in the GetLog.req that started this log upload." Set it to nil to leave the field absent. |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/logstatusnotification#Conf) | Conf is the LogStatusNotification.conf message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point in response to a LogStatusNotification.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/logstatusnotification#NewConf) | NewConf returns the LogStatusNotification.conf message. |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/logstatusnotification#Req) | Req is the LogStatusNotification.req message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/logstatusnotification#NewReq) | NewReq returns the LogStatusNotification.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/logstatusnotification#ReqFields) | ReqFields holds the fields of a LogStatusNotification.req message (Security Whitepaper section 5.13). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/logstatusnotification).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
