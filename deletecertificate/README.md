# deletecertificate

```go
import "github.com/evcorehq/ocpp16messages/deletecertificate"
```

Package deletecertificate implements the DeleteCertificate messages of the OCPP
1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.

The request goes from the Central System to the Charge Point. It deletes a
certificate from the Charge Point.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/deletecertificate#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/deletecertificate#hdr-Messages)

## Example

ExampleNewConf builds a DeleteCertificate.conf message (Security Whitepaper
section 5.4) with its required fields.

```go
msg, err := deletecertificate.NewConf(deletecertificate.ConfFields{
    Status: types.DeleteCertificateStatusEnumTypeAccepted,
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
| `Status` | `types.DeleteCertificateStatusEnumType` | Status is status, DeleteCertificateStatusEnumType, 1..1. Spec: "Required. Charge Point indicates if it can process the request." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CertificateHashData` | `types.CertificateHashDataType` | CertificateHashData is certificateHashData, CertificateHashDataType, 1..1. Spec: "Required. Indicates the certificate of which deletion is requested." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/deletecertificate#Conf) | Conf is the DeleteCertificate.conf message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System in response to a DeleteCertificate.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/deletecertificate#NewConf) | NewConf returns the DeleteCertificate.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/deletecertificate#ConfFields) | ConfFields holds the fields of a DeleteCertificate.conf message (Security Whitepaper section 5.4). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/deletecertificate#Req) | Req is the DeleteCertificate.req message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/deletecertificate#NewReq) | NewReq returns the DeleteCertificate.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/deletecertificate#ReqFields) | ReqFields holds the fields of a DeleteCertificate.req message (Security Whitepaper section 5.3). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/deletecertificate).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
