# certificatesigned

```go
import "github.com/evcorehq/ocpp16messages/certificatesigned"
```

Package certificatesigned implements the CertificateSigned messages of the OCPP
1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.

The request goes from the Central System to the Charge Point. It delivers the
certificate that SignCertificate asked for.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/certificatesigned#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/certificatesigned#hdr-Messages)

## Example

ExampleNewConf builds a CertificateSigned.conf message (Security Whitepaper
section 5.2) with its required fields.

```go
msg, err := certificatesigned.NewConf(certificatesigned.ConfFields{
    Status: types.CertificateSignedStatusEnumTypeAccepted,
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
| `Status` | `types.CertificateSignedStatusEnumType` | Status is status, CertificateSignedStatusEnumType, 1..1. Spec: "Required. Returns whether certificate signing has been accepted, otherwise rejected." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CertificateChain` | `string` | CertificateChain is certificateChain, string\[0..10000\], 1..1. Spec: "Required. The signed PEM encoded X.509 certificates. This can also contain the necessary sub CA certificates. The maximum size of this field is be limited by the configuration key: CertificateSignedMaxSize." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/certificatesigned#Conf) | Conf is the CertificateSigned.conf message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System in response to a CertificateSigned.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/certificatesigned#NewConf) | NewConf returns the CertificateSigned.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/certificatesigned#ConfFields) | ConfFields holds the fields of a CertificateSigned.conf message (Security Whitepaper section 5.2). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/certificatesigned#Req) | Req is the CertificateSigned.req message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/certificatesigned#NewReq) | NewReq returns the CertificateSigned.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/certificatesigned#ReqFields) | ReqFields holds the fields of a CertificateSigned.req message (Security Whitepaper section 5.1). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/certificatesigned).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
