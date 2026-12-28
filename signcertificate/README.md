# signcertificate

```go
import "github.com/evcorehq/ocpp16messages/signcertificate"
```

Package signcertificate implements the SignCertificate messages of the OCPP 1.6
Security Whitepaper, "Improved security for OCPP 1.6-J", Edition 4.

The request goes from the Charge Point to the Central System. It asks for a
signature on a certificate signing request.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signcertificate#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signcertificate#hdr-Messages)

## Example

ExampleNewConf builds a SignCertificate.conf message (Security Whitepaper
section 5.18) with its required fields.

```go
msg, err := signcertificate.NewConf(signcertificate.ConfFields{
    Status: types.GenericStatusEnumTypeAccepted,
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
| `Status` | `types.GenericStatusEnumType` | Status is status, GenericStatusEnumType, 1..1. Spec: "Required. Specifies whether the Central System can process the request." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Csr` | `string` | Csr is csr, string\[0..5500\], 1..1. Spec: "Required. The Charge Point SHALL send the public key in form of a Certificate Signing Request (CSR) as described in RFC 2986 \[14\] and then PEM encoded, using the SignCertificate.req message." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signcertificate#Conf) | Conf is the SignCertificate.conf message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point in response to a SignCertificate.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signcertificate#NewConf) | NewConf returns the SignCertificate.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signcertificate#ConfFields) | ConfFields holds the fields of a SignCertificate.conf message (Security Whitepaper section 5.18). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signcertificate#Req) | Req is the SignCertificate.req message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signcertificate#NewReq) | NewReq returns the SignCertificate.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signcertificate#ReqFields) | ReqFields holds the fields of a SignCertificate.req message (Security Whitepaper section 5.17). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/signcertificate).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
