# sendlocallist

```go
import "github.com/evcorehq/ocpp16messages/sendlocallist"
```

Package sendlocallist implements the Open Charge Point Protocol (OCPP) 1.6
SendLocalList message for EV charging.

The request goes from the Central System to the Charge Point. It sends the Local
Authorization List, whole or as changes.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/sendlocallist#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/sendlocallist#hdr-Messages)

## Example

ExampleNewConf builds a SendLocalList.conf message with status Accepted.

```go
conf, err := sendlocallist.NewConf(sendlocallist.ConfFields{
    Status: types.UpdateStatusAccepted,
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
| `Status` | `types.UpdateStatus` | Status is status, UpdateStatus, 1..1. Spec: "Required. This indicates whether the Charge Point has successfully received and applied the update of the local authorization list." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ListVersion` | `types.Integer` | ListVersion is listVersion, integer, 1..1. Spec (errata v4.0, item 3.52): "Required. In case of a full update this is the version number of the full list. In case of a differential update it is the version number of the list after the update has been applied. SHALL NOT be -1 or 0 as these have a special meaning in GetLocalListVersion.conf" |
| `LocalAuthorizationList` | `[]types.AuthorizationData` | LocalAuthorizationList is localAuthorizationList, AuthorizationData, 0..\*. Spec: "Optional. In case of a full update this contains the list of values that form the new local authorization list. In case of a differential update it contains the changes to be applied to the local authorization list in the Charge Point. Maximum number of AuthorizationData elements is available in the configuration key: SendLocalListMaxLength" |
| `UpdateType` | `types.UpdateType` | UpdateType is updateType, UpdateType, 1..1. Spec: "Required. This contains the type of update (full or differential) of this request." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/sendlocallist#Conf) | Conf is the OCPP 1.6 SendLocalList.conf message, sent by the Charge Point to the Central System in response to a SendLocalList.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/sendlocallist#NewConf) | NewConf returns the SendLocalList.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of UpdateStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/sendlocallist#ConfFields) | ConfFields holds the fields of a SendLocalList.conf message (section 6.42). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/sendlocallist#Req) | Req is the OCPP 1.6 SendLocalList.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/sendlocallist#NewReq) | NewReq returns the SendLocalList.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/sendlocallist#ReqFields) | ReqFields holds the fields of a SendLocalList.req message (section 6.41). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/sendlocallist).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
