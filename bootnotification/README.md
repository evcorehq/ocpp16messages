# bootnotification

```go
import "github.com/evcorehq/ocpp16messages/bootnotification"
```

Package bootnotification implements the Open Charge Point Protocol (OCPP) 1.6
BootNotification message for EV charging.

The request goes from the Charge Point to the Central System. It announces the
Charge Point after a start, and asks to be accepted.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/bootnotification#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/bootnotification#hdr-Messages)

## Example

ExampleNewConf builds a BootNotification.conf message that accepts the Charge
Point with a heartbeat interval of 300 seconds.

```go
currentTime, err := types.NewDateTime("2025-01-02T15:00:00Z")
if err != nil {
    fmt.Println(err)

    return
}

const heartbeatSeconds = 300

interval, err := types.NewInteger(heartbeatSeconds)
if err != nil {
    fmt.Println(err)

    return
}

conf, err := bootnotification.NewConf(bootnotification.ConfFields{
    CurrentTime: currentTime,
    Interval:    interval,
    Status:      types.RegistrationStatusAccepted,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", conf.Status())
fmt.Println("interval:", conf.Interval())
```

Output:

```text
status: Accepted
interval: 300
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CurrentTime` | `types.DateTime` | CurrentTime is currentTime, dateTime, 1..1. Spec: "Required. This contains the Central System’s current time." |
| `Interval` | `types.Integer` | Interval is interval, integer, 1..1. Spec: "Required. When RegistrationStatus is Accepted, this contains the heartbeat interval in seconds. If the Central System returns something other than Accepted, the value of the interval field indicates the minimum wait time before sending a next BootNotification request." |
| `Status` | `types.RegistrationStatus` | Status is status, RegistrationStatus, 1..1. Spec: "Required. This contains whether the Charge Point has been registered within the System Central." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ChargeBoxSerialNumber` | `*types.CiString25Type` | ChargeBoxSerialNumber is chargeBoxSerialNumber, CiString25Type, 0..1. Spec: "Optional. This contains a value that identifies the serial number of the Charge Box inside the Charge Point. Deprecated, will be removed in future version" |
| `ChargePointModel` | `types.CiString20Type` | ChargePointModel is chargePointModel, CiString20Type, 1..1. Spec: "Required. This contains a value that identifies the model of the ChargePoint." |
| `ChargePointSerialNumber` | `*types.CiString25Type` | ChargePointSerialNumber is chargePointSerialNumber, CiString25Type, 0..1. Spec: "Optional. This contains a value that identifies the serial number of the Charge Point." |
| `ChargePointVendor` | `types.CiString20Type` | ChargePointVendor is chargePointVendor, CiString20Type, 1..1. Spec: "Required. This contains a value that identifies the vendor of the ChargePoint." |
| `FirmwareVersion` | `*types.CiString50Type` | FirmwareVersion is firmwareVersion, CiString50Type, 0..1. Spec: "Optional. This contains the firmware version of the Charge Point." |
| `Iccid` | `*types.CiString20Type` | Iccid is iccid, CiString20Type, 0..1. Spec: "Optional. This contains the ICCID of the modem’s SIM card." |
| `Imsi` | `*types.CiString20Type` | Imsi is imsi, CiString20Type, 0..1. Spec: "Optional. This contains the IMSI of the modem’s SIM card." |
| `MeterSerialNumber` | `*types.CiString25Type` | MeterSerialNumber is meterSerialNumber, CiString25Type, 0..1. Spec: "Optional. This contains the serial number of the main electrical meter of the Charge Point." |
| `MeterType` | `*types.CiString25Type` | MeterType is meterType, CiString25Type, 0..1. Spec: "Optional. This contains the type of the main electrical meter of the Charge Point." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/bootnotification#Conf) | Conf is the OCPP 1.6 BootNotification.conf message, sent by the Central System to the Charge Point in response to a BootNotification.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/bootnotification#NewConf) | NewConf returns the BootNotification.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of RegistrationStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/bootnotification#ConfFields) | ConfFields holds the fields of a BootNotification.conf message (section 6.4). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/bootnotification#Req) | Req is the OCPP 1.6 BootNotification.req message, sent by the Charge Point to the Central System after start-up. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/bootnotification#NewReq) | NewReq returns the BootNotification.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/bootnotification#ReqFields) | ReqFields holds the fields of a BootNotification.req message (section 6.3). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/bootnotification).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
