# setchargingprofile

```go
import "github.com/evcorehq/ocpp16messages/setchargingprofile"
```

Package setchargingprofile implements the Open Charge Point Protocol (OCPP) 1.6
SetChargingProfile message for EV charging.

The request goes from the Central System to the Charge Point. It sets a charging
profile on a connector.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#hdr-Handling_Rules)
- [General Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#hdr-General_Rules)
- [Setting a Charging Profile at Start of a Transaction](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#hdr-Setting_a_Charging_Profile_at_Start_of_a_Transaction)
- [Setting a Charging Profile in a RemoteStartTransaction Request](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#hdr-Setting_a_Charging_Profile_in_a_RemoteStartTransaction_Request)
- [Setting a Charging Profile During a Transaction](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#hdr-Setting_a_Charging_Profile_During_a_Transaction)
- [Setting a Charging Profile Outside of a Transaction](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#hdr-Setting_a_Charging_Profile_Outside_of_a_Transaction)
- [Additional Notes on Profile Execution](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#hdr-Additional_Notes_on_Profile_Execution)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#hdr-Messages)

## Example

ExampleNewConf builds a SetChargingProfile.conf message with status Accepted.

```go
conf, err := setchargingprofile.NewConf(setchargingprofile.ConfFields{
    Status: types.ChargingProfileStatusAccepted,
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
| `Status` | `types.ChargingProfileStatus` | Status is status, ChargingProfileStatus, 1..1. Spec: "Required. Returns whether the Charge Point has been able to process the message successfully. This does not guarantee the schedule will be followed to the letter. There might be other constraints the Charge Point may need to take into account." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConnectorId` | `types.Integer` | ConnectorId is connectorId, integer, 1..1. Spec: "Required. The connector to which the charging profile applies. If connectorId = 0, the message contains an overall limit for the Charge Point." |
| `CsChargingProfiles` | `types.ChargingProfile` | CsChargingProfiles is csChargingProfiles, ChargingProfile, 1..1. Spec: "Required. The charging profile to be set at the Charge Point." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#Conf) | Conf is the OCPP 1.6 SetChargingProfile.conf message, sent by the Charge Point to the Central System in response to a SetChargingProfile.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#NewConf) | NewConf returns the SetChargingProfile.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of ChargingProfileStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#ConfFields) | ConfFields holds the fields of a SetChargingProfile.conf message (section 6.44). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#Req) | Req is the OCPP 1.6 SetChargingProfile.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#NewReq) | NewReq returns the SetChargingProfile.req message with the given fields, or an error if csChargingProfiles was not built by types.NewChargingProfile, such as the zero value types.ChargingProfile{}. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile#ReqFields) | ReqFields holds the fields of a SetChargingProfile.req message (section 6.43). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/setchargingprofile).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
