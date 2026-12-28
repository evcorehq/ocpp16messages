# getconfiguration

```go
import "github.com/evcorehq/ocpp16messages/getconfiguration"
```

Package getconfiguration implements the Open Charge Point Protocol (OCPP) 1.6
GetConfiguration message for EV charging.

The request goes from the Central System to the Charge Point. It reads
configuration keys.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getconfiguration#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getconfiguration#hdr-Messages)

## Example

ExampleNewConf builds a GetConfiguration.conf message with one known key and one
unknown key.

```go
key, err := types.NewCiString50Type("HeartbeatInterval")
if err != nil {
    fmt.Println(err)

    return
}

value, err := types.NewCiString500Type("300")
if err != nil {
    fmt.Println(err)

    return
}

unknownKey, err := types.NewCiString50Type("VendorKey")
if err != nil {
    fmt.Println(err)

    return
}

conf := getconfiguration.NewConf(getconfiguration.ConfFields{
    ConfigurationKey: []types.KeyValue{
        types.NewKeyValue(types.KeyValueFields{
            Key:      key,
            Readonly: false,
            Value:    &value,
        }),
    },
    UnknownKey: []types.CiString50Type{unknownKey},
})

for _, keyValue := range conf.ConfigurationKey() {
    fmt.Println("configurationKey:", keyValue.Key(), *keyValue.Value())
}

fmt.Println("unknownKey:", conf.UnknownKey())
```

Output:

```text
configurationKey: HeartbeatInterval 300
unknownKey: [VendorKey]
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConfigurationKey` | `[]types.KeyValue` | ConfigurationKey is configurationKey, KeyValue, 0..\*. Spec: "Optional. List of requested or known keys" |
| `UnknownKey` | `[]types.CiString50Type` | UnknownKey is unknownKey, CiString50Type, 0..\*. Spec: "Optional. Requested keys that are unknown" |

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Key` | `[]types.CiString50Type` | Key is key, CiString50Type, 0..\*. Spec: "Optional. List of keys for which the configuration value is requested." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getconfiguration#Conf) | Conf is the OCPP 1.6 GetConfiguration.conf message, sent by the Charge Point to the Central System in response to a GetConfiguration.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getconfiguration#NewConf) | NewConf returns the GetConfiguration.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getconfiguration#ConfFields) | ConfFields holds the fields of a GetConfiguration.conf message (section 6.24). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getconfiguration#Req) | Req is the OCPP 1.6 GetConfiguration.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getconfiguration#NewReq) | NewReq returns the GetConfiguration.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getconfiguration#ReqFields) | ReqFields holds the fields of a GetConfiguration.req message (section 6.23). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getconfiguration).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
