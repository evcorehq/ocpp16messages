# clearchargingprofile

```go
import "github.com/evcorehq/ocpp16messages/clearchargingprofile"
```

Package clearchargingprofile implements the Open Charge Point Protocol (OCPP)
1.6 ClearChargingProfile message for EV charging.

The request goes from the Central System to the Charge Point. It removes
charging profiles.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearchargingprofile#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearchargingprofile#hdr-Messages)

## Example

ExampleNewConf builds a ClearChargingProfile.conf message with status Accepted.

```go
conf, err := clearchargingprofile.NewConf(clearchargingprofile.ConfFields{
    Status: types.ClearChargingProfileStatusAccepted,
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
| `Status` | `types.ClearChargingProfileStatus` | Status is status, ClearChargingProfileStatus, 1..1. Spec: "Required. Indicates if the Charge Point was able to execute the request." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Id` | `*types.Integer` | Id is id, integer, 0..1. Spec: "Optional. The ID of the charging profile to clear." |
| `ConnectorId` | `*types.Integer` | ConnectorId is connectorId, integer, 0..1. Spec: "Optional. Specifies the ID of the connector for which to clear charging profiles. A connectorId of zero (0) specifies the charging profile for the overall Charge Point. Absence of this parameter means the clearing applies to all charging profiles that match the other criteria in the request." |
| `ChargingProfilePurpose` | `*types.ChargingProfilePurposeType` | ChargingProfilePurpose is chargingProfilePurpose, ChargingProfilePurposeType, 0..1. Spec: "Optional. Specifies to purpose of the charging profiles that will be cleared, if they meet the other criteria in the request." |
| `StackLevel` | `*types.Integer` | StackLevel is stackLevel, integer, 0..1. Spec: "Optional. specifies the stackLevel for which charging profiles will be cleared, if they meet the other criteria in the request" |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearchargingprofile#Conf) | Conf is the OCPP 1.6 ClearChargingProfile.conf message, sent by the Charge Point to the Central System in response to a ClearChargingProfile.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearchargingprofile#NewConf) | NewConf returns the ClearChargingProfile.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of ClearChargingProfileStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearchargingprofile#ConfFields) | ConfFields holds the fields of a ClearChargingProfile.conf message (section 6.14). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearchargingprofile#Req) | Req is the OCPP 1.6 ClearChargingProfile.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearchargingprofile#NewReq) | NewReq returns the ClearChargingProfile.req message with the given fields, or a \*types.ValidationError for the Field "chargingProfilePurpose" if chargingProfilePurpose is present and is not a value of ChargingProfilePurposeType (section 7.10). |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearchargingprofile#ReqFields) | ReqFields holds the fields of a ClearChargingProfile.req message (section 6.13). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/clearchargingprofile).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
