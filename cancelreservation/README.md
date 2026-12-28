# cancelreservation

```go
import "github.com/evcorehq/ocpp16messages/cancelreservation"
```

Package cancelreservation implements the Open Charge Point Protocol (OCPP) 1.6
CancelReservation message for EV charging.

The request goes from the Central System to the Charge Point. It cancels a
reservation.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/cancelreservation#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/cancelreservation#hdr-Messages)

## Example

ExampleNewConf builds a CancelReservation.conf message with status Accepted.

```go
conf, err := cancelreservation.NewConf(cancelreservation.ConfFields{
    Status: types.CancelReservationStatusAccepted,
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
| `Status` | `types.CancelReservationStatus` | Status is status, CancelReservationStatus, 1..1. Spec: "Required. This indicates the success or failure of the cancelling of a reservation by Central System." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ReservationId` | `types.Integer` | ReservationId is reservationId, integer, 1..1. Spec: "Required. Id of the reservation to cancel." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/cancelreservation#Conf) | Conf is the OCPP 1.6 CancelReservation.conf message, sent by the Charge Point to the Central System in response to a CancelReservation.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/cancelreservation#NewConf) | NewConf returns the CancelReservation.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of CancelReservationStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/cancelreservation#ConfFields) | ConfFields holds the fields of a CancelReservation.conf message (section 6.6). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/cancelreservation#Req) | Req is the OCPP 1.6 CancelReservation.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/cancelreservation#NewReq) | NewReq returns the CancelReservation.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/cancelreservation#ReqFields) | ReqFields holds the fields of a CancelReservation.req message (section 6.5). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/cancelreservation).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
