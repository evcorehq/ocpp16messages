# getdiagnostics

```go
import "github.com/evcorehq/ocpp16messages/getdiagnostics"
```

Package getdiagnostics implements the Open Charge Point Protocol (OCPP) 1.6
GetDiagnostics message for EV charging.

The request goes from the Central System to the Charge Point. It asks the Charge
Point to upload its diagnostics.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getdiagnostics#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getdiagnostics#hdr-Messages)

## Example

ExampleNewConf builds a GetDiagnostics.conf message with the name of the file
that the Charge Point will upload.

```go
fileName, err := types.NewCiString255Type("diagnostics.zip")
if err != nil {
    fmt.Println(err)

    return
}

conf := getdiagnostics.NewConf(getdiagnostics.ConfFields{
    FileName: &fileName,
})

fmt.Println("fileName:", *conf.FileName())
```

Output:

```text
fileName: diagnostics.zip
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `FileName` | `*types.CiString255Type` | FileName is fileName, CiString255Type, 0..1. Spec: "Optional. This contains the name of the file with diagnostic information that will be uploaded. This field is not present when no diagnostic information is available." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Location` | `string` | Location is location, anyURI, 1..1. Spec: "Required. This contains the location (directory) where the diagnostics file shall be uploaded to." |
| `Retries` | `*types.Integer` | Retries is retries, integer, 0..1. Spec: "Optional. This specifies how many times Charge Point must try to upload the diagnostics before giving up. If this field is not present, it is left to Charge Point to decide how many times it wants to retry." |
| `RetryInterval` | `*types.Integer` | RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The interval in seconds after which a retry may be attempted. If this field is not present, it is left to Charge Point to decide how long to wait between attempts." |
| `StartTime` | `*types.DateTime` | StartTime is startTime, dateTime, 0..1. Spec: "Optional. This contains the date and time of the oldest logging information to include in the diagnostics." |
| `StopTime` | `*types.DateTime` | StopTime is stopTime, dateTime, 0..1. Spec: "Optional. This contains the date and time of the latest logging information to include in the diagnostics." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getdiagnostics#Conf) | Conf is the OCPP 1.6 GetDiagnostics.conf message, sent by the Charge Point to the Central System in response to a GetDiagnostics.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getdiagnostics#NewConf) | NewConf returns the GetDiagnostics.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getdiagnostics#ConfFields) | ConfFields holds the fields of a GetDiagnostics.conf message (section 6.26). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getdiagnostics#Req) | Req is the OCPP 1.6 GetDiagnostics.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getdiagnostics#NewReq) | NewReq returns the GetDiagnostics.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getdiagnostics#ReqFields) | ReqFields holds the fields of a GetDiagnostics.req message (section 6.25). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getdiagnostics).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
