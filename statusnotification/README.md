# statusnotification

```go
import "github.com/evcorehq/ocpp16messages/statusnotification"
```

Package statusnotification implements the Open Charge Point Protocol (OCPP) 1.6
StatusNotification message for EV charging.

The request goes from the Charge Point to the Central System. It reports the
status or an error of a connector.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification#hdr-Handling_Rules)
- [Status Changes](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification#hdr-Status_Changes)
- [Status Definitions](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification#hdr-Status_Definitions)
- [Notes](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification#hdr-Notes)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification#hdr-Messages)

## Example

ExampleNewConf builds a StatusNotification.conf message. It has no fields.

```go
conf := statusnotification.NewConf()

fmt.Printf("%+v\n", conf)
```

Output:

```text
{}
```

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConnectorId` | `types.Integer` | ConnectorId is connectorId, integer connectorId >= 0, 1..1. Spec: "Required. The id of the connector for which the status is reported. Id '0' (zero) is used if the status is for the Charge Point main controller." |
| `ErrorCode` | `types.ChargePointErrorCode` | ErrorCode is errorCode, ChargePointErrorCode, 1..1. Spec: "Required. This contains the error code reported by the Charge Point." |
| `Info` | `*types.CiString50Type` | Info is info, CiString50Type, 0..1. Spec: "Optional. Additional free format information related to the error." |
| `Status` | `types.ChargePointStatus` | Status is status, ChargePointStatus, 1..1. Spec: "Required. This contains the current status of the Charge Point." |
| `Timestamp` | `*types.DateTime` | Timestamp is timestamp, dateTime, 0..1. Spec: "Optional. The time for which the status is reported. If absent time of receipt of the message will be assumed." |
| `VendorId` | `*types.CiString255Type` | VendorId is vendorId, CiString255Type, 0..1. Spec: "Optional. This identifies the vendor-specific implementation." |
| `VendorErrorCode` | `*types.CiString50Type` | VendorErrorCode is vendorErrorCode, CiString50Type, 0..1. Spec: "Optional. This contains the vendor-specific error code." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification#Conf) | Conf is the OCPP 1.6 StatusNotification.conf message, sent by the Central System to the Charge Point in response to a StatusNotification.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification#NewConf) | NewConf returns the StatusNotification.conf message. |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification#Req) | Req is the OCPP 1.6 StatusNotification.req message, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification#NewReq) | NewReq returns the StatusNotification.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification#ReqFields) | ReqFields holds the fields of a StatusNotification.req message (section 6.47). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/statusnotification).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
