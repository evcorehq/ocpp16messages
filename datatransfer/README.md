# datatransfer

```go
import "github.com/evcorehq/ocpp16messages/datatransfer"
```

Package datatransfer implements the Open Charge Point Protocol (OCPP) 1.6
DataTransfer message for EV charging.

Either side sends the request. It carries data that OCPP does not define, for
one vendor.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/datatransfer#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/datatransfer#hdr-Messages)

## Example

ExampleNewConf builds a DataTransfer.conf message with status Accepted.

```go
conf, err := datatransfer.NewConf(datatransfer.ConfFields{
    Status: types.DataTransferStatusAccepted,
    Data:   nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", conf.Status())
fmt.Println("data:", conf.Data())
```

Output:

```text
status: Accepted
data: <nil>
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.DataTransferStatus` | Status is status, DataTransferStatus, 1..1. Spec: "Required. This indicates the success or failure of the data transfer." |
| `Data` | `*string` | Data is data, Text Length undefined, 0..1. Spec: "Optional. Data in response to request." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `VendorId` | `types.CiString255Type` | VendorId is vendorId, CiString255Type, 1..1. Spec: "Required. This identifies the Vendor specific implementation" |
| `MessageId` | `*types.CiString50Type` | MessageId is messageId, CiString50Type, 0..1. Spec: "Optional. Additional identification field" |
| `Data` | `*string` | Data is data, Text Length undefined, 0..1. Spec: "Optional. Data without specified length or format." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/datatransfer#Conf) | Conf is the OCPP 1.6 DataTransfer.conf message, sent in response to a DataTransfer.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/datatransfer#NewConf) | NewConf returns the DataTransfer.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of DataTransferStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/datatransfer#ConfFields) | ConfFields holds the fields of a DataTransfer.conf message (section 6.16). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/datatransfer#Req) | Req is the OCPP 1.6 DataTransfer.req message, sent by the Central System to the Charge Point or by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/datatransfer#NewReq) | NewReq returns the DataTransfer.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/datatransfer#ReqFields) | ReqFields holds the fields of a DataTransfer.req message (section 6.15). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/datatransfer).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
