# changeavailability

```go
import "github.com/evcorehq/ocpp16messages/changeavailability"
```

Package changeavailability implements the Open Charge Point Protocol (OCPP) 1.6
ChangeAvailability message for EV charging.

The request goes from the Central System to the Charge Point. It takes the
Charge Point or a connector in or out of service.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeavailability#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeavailability#hdr-Messages)

## Example

ExampleNewConf builds a ChangeAvailability.conf message with status Accepted.

```go
conf, err := changeavailability.NewConf(changeavailability.ConfFields{
    Status: types.AvailabilityStatusAccepted,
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
| `Status` | `types.AvailabilityStatus` | Status is status, AvailabilityStatus, 1..1. Spec: "Required. This indicates whether the Charge Point is able to perform the availability change." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConnectorId` | `types.Integer` | ConnectorId is connectorId, integer connectorId >= 0, 1..1. Spec: "Required. The id of the connector for which availability needs to change. Id '0' (zero) is used if the availability of the Charge Point and all its connectors needs to change." |
| `Type` | `types.AvailabilityType` | Type is type, AvailabilityType, 1..1. Spec: "Required. This contains the type of availability change that the Charge Point should perform." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeavailability#Conf) | Conf is the OCPP 1.6 ChangeAvailability.conf message, sent by the Charge Point to the Central System in response to a ChangeAvailability.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeavailability#NewConf) | NewConf returns the ChangeAvailability.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of AvailabilityStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeavailability#ConfFields) | ConfFields holds the fields of a ChangeAvailability.conf message (section 6.8). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeavailability#Req) | Req is the OCPP 1.6 ChangeAvailability.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeavailability#NewReq) | NewReq returns the ChangeAvailability.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeavailability#ReqFields) | ReqFields holds the fields of a ChangeAvailability.req message (section 6.7). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeavailability).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
