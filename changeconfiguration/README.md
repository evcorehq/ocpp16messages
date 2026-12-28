# changeconfiguration

```go
import "github.com/evcorehq/ocpp16messages/changeconfiguration"
```

Package changeconfiguration implements the Open Charge Point Protocol (OCPP) 1.6
ChangeConfiguration message for EV charging.

The request goes from the Central System to the Charge Point. It writes one
configuration key.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeconfiguration#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeconfiguration#hdr-Messages)

## Example

ExampleNewConf builds a ChangeConfiguration.conf message with status Accepted.

```go
conf, err := changeconfiguration.NewConf(changeconfiguration.ConfFields{
    Status: types.ConfigurationStatusAccepted,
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
| `Status` | `types.ConfigurationStatus` | Status is status, ConfigurationStatus, 1..1. Spec: "Required. Returns whether configuration change has been accepted." |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Key` | `types.CiString50Type` | Key is key, CiString50Type, 1..1. Spec: "Required. The name of the configuration setting to change. See for standard configuration key names and associated values" |
| `Value` | `types.CiString500Type` | Value is value, CiString500Type, 1..1. Spec: "Required. The new value as string for the setting. See for standard configuration key names and associated values" |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeconfiguration#Conf) | Conf is the OCPP 1.6 ChangeConfiguration.conf message, sent by the Charge Point to the Central System in response to a ChangeConfiguration.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeconfiguration#NewConf) | NewConf returns the ChangeConfiguration.conf message with the given fields, or a \*types.ValidationError for the Field "status" if status is empty (it wraps types.ErrEmptyValue) or not a value of ConfigurationStatus (it wraps types.ErrInvalidValue). |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeconfiguration#ConfFields) | ConfFields holds the fields of a ChangeConfiguration.conf message (section 6.10). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeconfiguration#Req) | Req is the OCPP 1.6 ChangeConfiguration.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeconfiguration#NewReq) | NewReq returns the ChangeConfiguration.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeconfiguration#ReqFields) | ReqFields holds the fields of a ChangeConfiguration.req message (section 6.9). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/changeconfiguration).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
