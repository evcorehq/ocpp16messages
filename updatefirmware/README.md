# updatefirmware

```go
import "github.com/evcorehq/ocpp16messages/updatefirmware"
```

Package updatefirmware implements the Open Charge Point Protocol (OCPP) 1.6
UpdateFirmware message for EV charging.

The request goes from the Central System to the Charge Point. It asks the Charge
Point to download and install firmware.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware#hdr-Handling_Rules)
- [Charge Point Behavior](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware#hdr-Charge_Point_Behavior)
- [Installation Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware#hdr-Installation_Rules)
- [Optional Best Practices](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware#hdr-Optional_Best_Practices)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware#hdr-Messages)

## Example

ExampleNewConf builds an UpdateFirmware.conf message. It has no fields.

```go
conf := updatefirmware.NewConf()

fmt.Printf("%+v\n", conf)
```

Output:

```text
{}
```

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Location` | `string` | Location is location, anyURI, 1..1. Spec: "Required. This contains a string containing a URI pointing to a location from which to retrieve the firmware." |
| `Retries` | `*types.Integer` | Retries is retries, integer, 0..1. Spec: "Optional. This specifies how many times Charge Point must try to download the firmware before giving up. If this field is not present, it is left to Charge Point to decide how many times it wants to retry." |
| `RetrieveDate` | `types.DateTime` | RetrieveDate is retrieveDate, dateTime, 1..1. Spec: "Required. This contains the date and time after which the Charge Point is allowed to retrieve the (new) firmware." |
| `RetryInterval` | `*types.Integer` | RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The interval in seconds after which a retry may be attempted. If this field is not present, it is left to Charge Point to decide how long to wait between attempts." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware#Conf) | Conf is the OCPP 1.6 UpdateFirmware.conf message, sent by the Charge Point to the Central System in response to an UpdateFirmware.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware#NewConf) | NewConf returns the UpdateFirmware.conf message. |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware#Req) | Req is the OCPP 1.6 UpdateFirmware.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware#NewReq) | NewReq returns the UpdateFirmware.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware#ReqFields) | ReqFields holds the fields of an UpdateFirmware.req message (section 6.55). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/updatefirmware).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
