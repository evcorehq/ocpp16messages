# check

```go
import "github.com/evcorehq/ocpp16messages/internal/check"
```

Only this module can import this package.

Package check holds the helpers that the message packages use to report a
validation failure in the error model of ocpp16types: every failure is a
[\*types.ValidationError] whose Field is the path of the field in the message,
in the spec spelling, such as "idTagInfo.status".

It is internal, so it is not part of the public API.

## Reference

| Name | What it is |
| --- | --- |
| [`AboveZero`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#AboveZero) | AboveZero returns nil if value is more than 0, and otherwise a \*types.ValidationError for field with the given rule and section. |
| [`AtLeastZero`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#AtLeastZero) | AtLeastZero returns nil if value is 0 or more, and otherwise a \*types.ValidationError for field with the given rule and section. |
| [`CertificateHashData`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#CertificateHashData) | CertificateHashData checks value with types.NewCertificateHashDataType. |
| [`CertificateHashDataList`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#CertificateHashDataList) | CertificateHashDataList checks each item of the list field values with CertificateHashData. |
| [`ChargingProfile`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#ChargingProfile) | ChargingProfile checks value with types.NewChargingProfile. |
| [`ChargingSchedule`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#ChargingSchedule) | ChargingSchedule checks value with types.NewChargingSchedule. |
| [`Empty`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#Empty) | Empty returns a \*types.ValidationError that wraps types.ErrEmptyValue for a required field of a message that holds no value. |
| [`IdTagInfo`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#IdTagInfo) | IdTagInfo checks value with types.NewIdTagInfo. |
| [`InField`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#InField) | InField adds field to the front of the Field path of every \*types.ValidationError in err, and returns err. |
| [`Index`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#Index) | Index returns the path of the item at index in the list field, for example Index("meterValue", 0) returns "meterValue\[0\]". |
| [`Invalid`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#Invalid) | Invalid returns a \*types.ValidationError that wraps types.ErrInvalidValue, for a rule of chapter 6. |
| [`MeterValue`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#MeterValue) | MeterValue checks value with types.NewMeterValue. |
| [`MeterValues`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#MeterValues) | MeterValues checks each item of the list field values with MeterValue. |
| [`OptionalEnum`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#OptionalEnum) | OptionalEnum checks an optional enumeration field of a message. |
| [`PEMString`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#PEMString) | PEMString is String for a field that holds PEM encoded certificates, such as certificateChain of CertificateSigned.req. |
| [`RequiredEnum`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#RequiredEnum) | RequiredEnum checks a required enumeration field of a message. |
| [`RequiredList`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#RequiredList) | RequiredList returns nil when a list field of cardinality 1..\* holds at least one item, and otherwise the error of Empty for it. |
| [`String`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check#String) | String checks a field of field type string\[0..N\] of the Security Whitepaper. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/check).
This package is part of [`ocpp16messages`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[\*types.ValidationError]: https://pkg.go.dev/github.com/evcorehq/ocpp16types#ValidationError
