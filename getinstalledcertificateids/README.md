# getinstalledcertificateids

```go
import "github.com/evcorehq/ocpp16messages/getinstalledcertificateids"
```

Package getinstalledcertificateids implements the GetInstalledCertificateIds
messages of the OCPP 1.6 Security Whitepaper, "Improved security for OCPP
1.6-J", Edition 4.

The request goes from the Central System to the Charge Point. It lists the
certificates installed in the Charge Point.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getinstalledcertificateids#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getinstalledcertificateids#hdr-Messages)

## Example

ExampleNewConf builds a GetInstalledCertificateIds.conf message (Security
Whitepaper section 5.8) with its required fields.

```go
serial, err := types.NewCiString40Type("FFF")
if err != nil {
    fmt.Println(err)

    return
}

nameHash, err := types.NewCiString128Type("6A0B1C2D3E4F")
if err != nil {
    fmt.Println(err)

    return
}

keyHash, err := types.NewCiString128Type("0F1E2D3C4B5A")
if err != nil {
    fmt.Println(err)

    return
}

hashData, err := types.NewCertificateHashDataType(
    types.CertificateHashDataTypeFields{
        HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
        IssuerNameHash: nameHash,
        IssuerKeyHash:  keyHash,
        SerialNumber:   serial,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

status := types.GetInstalledCertificateStatusEnumTypeAccepted

msg, err := getinstalledcertificateids.NewConf(
    getinstalledcertificateids.ConfFields{
        Status:              status,
        CertificateHashData: []types.CertificateHashDataType{hashData},
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", msg.Status())
fmt.Println("certificateHashData:", len(msg.CertificateHashData()), "item")
```

Output:

```text
status: Accepted
certificateHashData: 1 item
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GetInstalledCertificateStatusEnumType` | Status is status, GetInstalledCertificateStatusEnumType, 1..1. Spec: "Required. Charge Point indicates if it can process the request." |
| `CertificateHashData` | `[]types.CertificateHashDataType` | CertificateHashData is certificateHashData, CertificateHashDataType, 0..\*. Spec: "Optional. The Charge Point includes the Certificate information for each available certificate." A nil or empty slice means the message has none. |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CertificateType` | `types.CertificateUseEnumType` | CertificateType is certificateType, CertificateUseEnumType, 1..1. Spec: "Required. Indicates the type of certificates requested." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getinstalledcertificateids#Conf) | Conf is the GetInstalledCertificateIds.conf message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System in response to a GetInstalledCertificateIds.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getinstalledcertificateids#NewConf) | NewConf returns the GetInstalledCertificateIds.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getinstalledcertificateids#ConfFields) | ConfFields holds the fields of a GetInstalledCertificateIds.conf message (Security Whitepaper section 5.8). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getinstalledcertificateids#Req) | Req is the GetInstalledCertificateIds.req message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getinstalledcertificateids#NewReq) | NewReq returns the GetInstalledCertificateIds.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getinstalledcertificateids#ReqFields) | ReqFields holds the fields of a GetInstalledCertificateIds.req message (Security Whitepaper section 5.7). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getinstalledcertificateids).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
