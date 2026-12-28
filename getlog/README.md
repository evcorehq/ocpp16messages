# getlog

```go
import "github.com/evcorehq/ocpp16messages/getlog"
```

Package getlog implements the GetLog messages of the OCPP 1.6 Security
Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.

The request goes from the Central System to the Charge Point. It asks the Charge
Point to upload a log file.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlog#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlog#hdr-Messages)

## Example

ExampleNewConf builds a GetLog.conf message (Security Whitepaper section 5.10)
with its required fields.

```go
msg, err := getlog.NewConf(getlog.ConfFields{
    Status:   types.LogStatusEnumTypeAccepted,
    Filename: nil,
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
| `Status` | `types.LogStatusEnumType` | Status is status, LogStatusEnumType, 1..1. Spec: "Required. This field indicates whether the Charge Point was able to accept the request." |
| `Filename` | `*string` | Filename is filename, string\[0..255\], 0..1. Spec: "Optional. This contains the name of the log file that will be uploaded. This field is not present when no logging information is available." Set it to nil to leave the field absent. |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `LogType` | `types.LogEnumType` | LogType is logType, LogEnumType, 1..1. Spec: "Required. This contains the type of log file that the Charge Point should send." |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this request" |
| `Retries` | `*types.Integer` | Retries is retries, integer, 0..1. Spec: "Optional. This specifies how many times the Charge Point must try to upload the log before giving up. If this field is not present, it is left to Charge Point to decide how many times it wants to retry." Set it to nil to leave the field absent. |
| `RetryInterval` | `*types.Integer` | RetryInterval is retryInterval, integer, 0..1. Spec: "Optional. The interval in seconds after which a retry may be attempted. If this field is not present, it is left to Charge Point to decide how long to wait between attempts." Set it to nil to leave the field absent. |
| `Log` | `types.LogParametersType` | Log is log, LogParametersType, 1..1. Spec: "Required. This field specifies the requested log and the location to which the log should be sent." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlog#Conf) | Conf is the GetLog.conf message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System in response to a GetLog.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlog#NewConf) | NewConf returns the GetLog.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlog#ConfFields) | ConfFields holds the fields of a GetLog.conf message (Security Whitepaper section 5.10). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlog#Req) | Req is the GetLog.req message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlog#NewReq) | NewReq returns the GetLog.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlog#ReqFields) | ReqFields holds the fields of a GetLog.req message (Security Whitepaper section 5.9). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlog).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
