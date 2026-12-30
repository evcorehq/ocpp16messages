# getcompositeschedule

```go
import "github.com/evcorehq/ocpp16messages/getcompositeschedule"
```

Package getcompositeschedule implements the Open Charge Point Protocol (OCPP)
1.6 GetCompositeSchedule message for EV charging.

The request goes from the Central System to the Charge Point. It asks for the
schedule that results from all charging profiles.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getcompositeschedule#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getcompositeschedule#hdr-Messages)

## Example

ExampleNewConf builds a GetCompositeSchedule.conf message with status Rejected.
Section 6.22: if status is "Rejected", the other fields may be absent.

```go
conf, err := getcompositeschedule.NewConf(getcompositeschedule.ConfFields{
    Status:           types.GetCompositeScheduleStatusRejected,
    ConnectorId:      nil,
    ScheduleStart:    nil,
    ChargingSchedule: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", conf.Status())
fmt.Println("chargingSchedule:", conf.ChargingSchedule())
```

Output:

```text
status: Rejected
chargingSchedule: <nil>
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GetCompositeScheduleStatus` | Status is status, GetCompositeScheduleStatus, 1..1. Spec: "Required. Status of the request. The Charge Point will indicate if it was able to process the request" |
| `ConnectorId` | `*types.Integer` | ConnectorId is connectorId, integer, 0..1. Spec: "Optional. The charging schedule contained in this notification applies to a Connector." |
| `ScheduleStart` | `*types.DateTime` | ScheduleStart is scheduleStart, dateTime, 0..1. Spec: "Optional. Time. Periods contained in the charging profile are relative to this point in time. If status is "Rejected", this field may be absent." |
| `ChargingSchedule` | `*types.ChargingSchedule` | ChargingSchedule is chargingSchedule, ChargingSchedule, 0..1. Spec: "Optional. Planned Composite Charging Schedule, the energy consumption over time. Always relative to ScheduleStart. If status is "Rejected", this field may be absent." Its startSchedule must be nil (errata v4.0, item 3.57). |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConnectorId` | `types.Integer` | ConnectorId is connectorId, integer, 1..1. Spec: "Required. The ID of the Connector for which the schedule is requested. When ConnectorId=0, the Charge Point will calculate the expected consumption for the grid connection." |
| `Duration` | `types.Integer` | Duration is duration, integer, 1..1. Spec: "Required. Time in seconds. length of requested schedule" |
| `ChargingRateUnit` | `*types.ChargingRateUnitType` | ChargingRateUnit is chargingRateUnit, ChargingRateUnitType, 0..1. Spec: "Optional. Can be used to force a power or current profile" |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getcompositeschedule#Conf) | Conf is the OCPP 1.6 GetCompositeSchedule.conf message, sent by the Charge Point to the Central System in response to a GetCompositeSchedule.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getcompositeschedule#NewConf) | NewConf returns the GetCompositeSchedule.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getcompositeschedule#ConfFields) | ConfFields holds the fields of a GetCompositeSchedule.conf message (section 6.22). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getcompositeschedule#Req) | Req is the OCPP 1.6 GetCompositeSchedule.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getcompositeschedule#NewReq) | NewReq returns the GetCompositeSchedule.req message with the given fields, or a \*types.ValidationError for the Field "chargingRateUnit" if chargingRateUnit is present and is not a value of ChargingRateUnitType (section 7.12). |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getcompositeschedule#ReqFields) | ReqFields holds the fields of a GetCompositeSchedule.req message (section 6.21). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getcompositeschedule).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
