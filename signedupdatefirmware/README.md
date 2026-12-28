# signedupdatefirmware

```go
import "github.com/evcorehq/ocpp16messages/signedupdatefirmware"
```

Package signedupdatefirmware implements the SignedUpdateFirmware messages of the
OCPP 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.

The request goes from the Central System to the Charge Point. It asks the Charge
Point to install firmware that has a signature.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedupdatefirmware#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedupdatefirmware#hdr-Messages)

## Example

ExampleNewConf builds a SignedUpdateFirmware.conf message (Security Whitepaper
section 5.22) with its required fields.

```go
msg, err := signedupdatefirmware.NewConf(signedupdatefirmware.ConfFields{
    Status: types.UpdateFirmwareStatusEnumTypeAccepted,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", msg.Status())
```

Output:

```text
status: Accepted
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.UpdateFirmwareStatusEnumType` | Status is status, UpdateFirmwareStatusEnumType, 1..1. Spec: "Required. This field indicates whether the Charge Point was able to accept the request." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Retries` | `*types.Integer` | Retries is retries, integer, 0..1. Spec: "Optional. This specifies how many times Charge Point must try to download the firmware before giving up. If this field is not present, it is left to Charge Point to decide how many times it wants to retry." Set it to nil to leave the field absent. |
| `RetryInterval` | `*types.Integer` | RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The interval in seconds after which a retry may be attempted. If this field is not present, it is left to Charge Point to decide how long to wait between attempts." Set it to nil to leave the field absent. |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this request" |
| `Firmware` | `types.FirmwareType` | Firmware is firmware, FirmwareType, 1..1. Spec: "Required. Specifies the firmware to be updated on the Charge Point." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedupdatefirmware#Conf) | Conf is the SignedUpdateFirmware.conf message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System in response to a SignedUpdateFirmware.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedupdatefirmware#NewConf) | NewConf returns the SignedUpdateFirmware.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedupdatefirmware#ConfFields) | ConfFields holds the fields of a SignedUpdateFirmware.conf message (Security Whitepaper section 5.22). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedupdatefirmware#Req) | Req is the SignedUpdateFirmware.req message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedupdatefirmware#NewReq) | NewReq returns the SignedUpdateFirmware.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedupdatefirmware#ReqFields) | ReqFields holds the fields of a SignedUpdateFirmware.req message (Security Whitepaper section 5.21). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signedupdatefirmware).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
