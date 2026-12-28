# reservenow

```go
import "github.com/evcorehq/ocpp16messages/reservenow"
```

Package reservenow implements the Open Charge Point Protocol (OCPP) 1.6
ReserveNow message for EV charging.

The request goes from the Central System to the Charge Point. It reserves a
connector for an idTag.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#hdr-Handling_Rules)
- [Behavior and Responses](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#hdr-Behavior_and_Responses)
- [Reserved Connector Behavior](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#hdr-Reserved_Connector_Behavior)
- [Parent idTag Handling](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#hdr-Parent_idTag_Handling)
- [Reservation Termination](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#hdr-Reservation_Termination)
- [Expired Reservations](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#hdr-Expired_Reservations)
- [Authorization Cache](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#hdr-Authorization_Cache)
- [Recommendation](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#hdr-Recommendation)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#hdr-Messages)

## Example

ExampleNewConf builds a ReserveNow.conf message with status Accepted.

```go
conf, err := reservenow.NewConf(reservenow.ConfFields{
    Status: types.ReservationStatusAccepted,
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
| `Status` | `types.ReservationStatus` | Status is status, ReservationStatus, 1..1. Spec: "Required. This indicates the success or failure of the reservation." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConnectorId` | `types.Integer` | ConnectorId is connectorId, integer connectorId >= 0, 1..1. Spec: "Required. This contains the id of the connector to be reserved. A value of 0 means that the reservation is not for a specific connector." |
| `ExpiryDate` | `types.DateTime` | ExpiryDate is expiryDate, dateTime, 1..1. Spec: "Required. This contains the date and time when the reservation ends." |
| `IdTag` | `types.IdToken` | IdTag is idTag, IdToken, 1..1. Spec: "Required. The identifier for which the Charge Point has to reserve a connector." |
| `ParentIdTag` | `*types.IdToken` | ParentIdTag is parentIdTag, IdToken, 0..1. Spec: "Optional. The parent idTag." |
| `ReservationId` | `types.Integer` | ReservationId is reservationId, integer, 1..1. Spec: "Required. Unique id for this reservation." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#Conf) | Conf is the OCPP 1.6 ReserveNow.conf message, sent by the Charge Point to the Central System in response to a ReserveNow.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#NewConf) | NewConf returns the ReserveNow.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of ReservationStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#ConfFields) | ConfFields holds the fields of a ReserveNow.conf message (section 6.38). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#Req) | Req is the OCPP 1.6 ReserveNow.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#NewReq) | NewReq returns the ReserveNow.req message with the given fields, or a \*types.ValidationError for the Field "connectorId" that wraps types.ErrInvalidValue if connectorId is less than 0 (rule "integer connectorId >= 0"). |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow#ReqFields) | ReqFields holds the fields of a ReserveNow.req message (section 6.37). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/reservenow).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
