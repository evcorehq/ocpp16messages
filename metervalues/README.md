# metervalues

```go
import "github.com/evcorehq/ocpp16messages/metervalues"
```

Package metervalues implements the Open Charge Point Protocol (OCPP) 1.6
MeterValues message for EV charging.

The request goes from the Charge Point to the Central System. It sends meter
samples.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/metervalues#hdr-Handling_Rules)
- [Notes](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/metervalues#hdr-Notes)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/metervalues#hdr-Messages)

## Example

ExampleNewConf builds a MeterValues.conf message. It has no fields.

```go
conf := metervalues.NewConf()

fmt.Printf("%+v\n", conf)
```

Output:

```text
{}
```

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConnectorId` | `types.Integer` | ConnectorId is connectorId, integer connectorId >= 0, 1..1. Spec: "Required. This contains a number (>0) designating a connector of the Charge Point.‘0’ (zero) is used to designate the main powermeter." |
| `TransactionId` | `*types.Integer` | TransactionId is transactionId, integer, 0..1. Spec: "Optional. The transaction to which these meter samples are related." |
| `MeterValue` | `[]types.MeterValue` | MeterValue is meterValue, MeterValue, 1..\*. Spec: "Required. The sampled meter values with timestamps." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/metervalues#Conf) | Conf is the OCPP 1.6 MeterValues.conf message, sent by the Central System to the Charge Point in response to a MeterValues.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/metervalues#NewConf) | NewConf returns the MeterValues.conf message. |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/metervalues#Req) | Req is the OCPP 1.6 MeterValues.req message, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/metervalues#NewReq) | NewReq returns the MeterValues.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/metervalues#ReqFields) | ReqFields holds the fields of a MeterValues.req message (section 6.31). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/metervalues).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
