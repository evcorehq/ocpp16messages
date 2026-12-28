# installcertificate

```go
import "github.com/evcorehq/ocpp16messages/installcertificate"
```

Package installcertificate implements the InstallCertificate messages of the
OCPP 1.6 Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.

The request goes from the Central System to the Charge Point. It installs a root
certificate.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/installcertificate#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/installcertificate#hdr-Messages)

## Example

ExampleNewConf builds a InstallCertificate.conf message (Security Whitepaper
section 5.12) with its required fields.

```go
msg, err := installcertificate.NewConf(installcertificate.ConfFields{
    Status: types.CertificateStatusEnumTypeAccepted,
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
| `Status` | `types.CertificateStatusEnumType` | Status is status, CertificateStatusEnumType, 1..1. Spec: "Required. Charge Point indicates if installation was successful." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CertificateType` | `types.CertificateUseEnumType` | CertificateType is certificateType, CertificateUseEnumType, 1..1. Spec: "Required. Indicates the certificate type that is sent." |
| `Certificate` | `string` | Certificate is certificate, string\[0..5500\], 1..1. Spec: "Required. An PEM encoded X.509 certificate." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/installcertificate#Conf) | Conf is the InstallCertificate.conf message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System in response to a InstallCertificate.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/installcertificate#NewConf) | NewConf returns the InstallCertificate.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/installcertificate#ConfFields) | ConfFields holds the fields of a InstallCertificate.conf message (Security Whitepaper section 5.12). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/installcertificate#Req) | Req is the InstallCertificate.req message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/installcertificate#NewReq) | NewReq returns the InstallCertificate.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/installcertificate#ReqFields) | ReqFields holds the fields of a InstallCertificate.req message (Security Whitepaper section 5.11). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/installcertificate).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
