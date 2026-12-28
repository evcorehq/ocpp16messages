# testutil

```go
import "github.com/evcorehq/ocpp16messages/internal/testutil"
```

Only this module can import this package.

Package testutil holds format strings for test failure messages that the tests
in this module share. It is internal, so it is not part of the public API.

## Reference

| Name | What it is |
| --- | --- |
| [`AssertFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#AssertFields) | AssertFields fails the test unless err wraps target and holds one \*types.ValidationError for each of fields, in that order. |
| [`AuthorizationDataList`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#AuthorizationDataList) |  |
| [`BuildAuthorizationData`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildAuthorizationData) | BuildAuthorizationData builds an AuthorizationData from input. |
| [`BuildAuthorizationDataList`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildAuthorizationDataList) | BuildAuthorizationDataList builds every AuthorizationData of inputs. |
| [`BuildChargingProfile`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildChargingProfile) | BuildChargingProfile builds a ChargingProfile from input. |
| [`BuildChargingSchedule`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildChargingSchedule) | BuildChargingSchedule builds a ChargingSchedule from input. |
| [`BuildChargingSchedulePeriod`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildChargingSchedulePeriod) | BuildChargingSchedulePeriod builds a ChargingSchedulePeriod from input. |
| [`BuildIdTagInfo`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildIdTagInfo) | BuildIdTagInfo builds an IdTagInfo from input. |
| [`BuildKeyValue`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildKeyValue) | BuildKeyValue builds a KeyValue from input. |
| [`BuildKeyValues`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildKeyValues) | BuildKeyValues builds every KeyValue of inputs. |
| [`BuildMeterValue`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildMeterValue) | BuildMeterValue builds a MeterValue from input. |
| [`BuildMeterValues`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildMeterValues) | BuildMeterValues builds every MeterValue of inputs. |
| [`BuildSampledValue`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#BuildSampledValue) | BuildSampledValue builds a SampledValue from input. |
| [`CertificateHashData`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CertificateHashData) | CertificateHashData returns a valid CertificateHashDataType: SHA256 hashes in hexbinary format and the serial number 4095, "FFF" (Security Whitepaper section 6.1). |
| [`ChargingProfile`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ChargingProfile) | ChargingProfile returns the result of BuildChargingProfile. |
| [`ChargingSchedule`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ChargingSchedule) | ChargingSchedule returns the result of BuildChargingSchedule. |
| [`CiString128`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString128) | CiString128 returns the CiString128Type for value. |
| [`CiString20`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString20) | CiString20 returns the CiString20Type for value. |
| [`CiString25`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString25) | CiString25 returns the CiString25Type for value. |
| [`CiString255`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString255) | CiString255 returns the CiString255Type for value. |
| [`CiString40`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString40) | CiString40 returns the CiString40Type for value. |
| [`CiString50`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString50) | CiString50 returns the CiString50Type for value. |
| [`CiString500`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString500) | CiString500 returns the CiString500Type for value. |
| [`DateTime`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#DateTime) | DateTime returns the DateTime for value, an RFC 3339 date and time. |
| [`Firmware`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#Firmware) | Firmware returns a valid FirmwareType without installDateTime (Security Whitepaper section 6.9). |
| [`IdTagInfo`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#IdTagInfo) | IdTagInfo returns the result of BuildIdTagInfo. |
| [`IdToken`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#IdToken) | IdToken returns the IdToken for value. |
| [`Integer`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#Integer) | Integer returns the Integer for value. |
| [`IsText`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#IsText) | IsText reports whether each character of value is printable ASCII (32 to 126) or one of extra. |
| [`KeyValues`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#KeyValues) | KeyValues returns the result of BuildKeyValues. |
| [`LogParameters`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#LogParameters) | LogParameters returns a valid LogParametersType with a remoteLocation and no timestamps (Security Whitepaper section 6.14). |
| [`MeterValues`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#MeterValues) | MeterValues returns the result of BuildMeterValues. |
| [`RunConcurrent`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#RunConcurrent) | RunConcurrent runs check raceIterations times in each of raceWorkers goroutines, and fails t with the first error that check returns. |
| [`SimpleMeterValue`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#SimpleMeterValue) | SimpleMeterValue returns a MeterValue at timestamp, an RFC 3339 date and time, with one sampled value that holds value and no optional field. |
| [`WantEnumErr`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#WantEnumErr) | WantEnumErr fails the test unless err is nil exactly when valid is true, and wraps ErrEmptyValue for an empty value and ErrInvalidValue otherwise. |
| [`AuthorizationDataInput`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#AuthorizationDataInput) |  |
| [`ChargingProfileInput`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ChargingProfileInput) | ChargingProfileInput holds the raw values of a ChargingProfile (section 7.8). |
| [`ChargingScheduleInput`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ChargingScheduleInput) | ChargingScheduleInput holds the raw values of a ChargingSchedule (section 7.13). |
| [`ChargingSchedulePeriodInput`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ChargingSchedulePeriodInput) | ChargingSchedulePeriodInput holds the raw values of a ChargingSchedulePeriod (section 7.14). |
| [`IdTagInfoInput`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#IdTagInfoInput) | IdTagInfoInput holds the raw values of an IdTagInfo (section 7.27). |
| [`KeyValueInput`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#KeyValueInput) | KeyValueInput holds the raw values of a KeyValue (section 7.29). |
| [`MeterValueInput`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#MeterValueInput) | MeterValueInput holds the raw values of a MeterValue (section 7.33). |
| [`SampledValueInput`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#SampledValueInput) | SampledValueInput holds the raw values of a SampledValue (section 7.43). |
| [`CiString20Max`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString20Max) | Maximum lengths of the CiString types (sections 7.15 to 7.19), for tests that build input at or over the limit. |
| [`CiString25Max`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString25Max) | Maximum lengths of the CiString types (sections 7.15 to 7.19), for tests that build input at or over the limit. |
| [`CiString50Max`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString50Max) | Maximum lengths of the CiString types (sections 7.15 to 7.19), for tests that build input at or over the limit. |
| [`CiString255Max`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString255Max) | Maximum lengths of the CiString types (sections 7.15 to 7.19), for tests that build input at or over the limit. |
| [`CiString500Max`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#CiString500Max) | Maximum lengths of the CiString types (sections 7.15 to 7.19), for tests that build input at or over the limit. |
| [`ErrorUnexpectedError`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ErrorUnexpectedError) | ErrorUnexpectedError formats an error that was not expected. |
| [`ErrorWantContains`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ErrorWantContains) | ErrorWantContains formats an error that does not contain the expected text. |
| [`ErrorWantNil`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ErrorWantNil) | ErrorWantNil formats a nil error where an error was expected. |
| [`ErrorWantNonNil`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ErrorWantNonNil) | ErrorWantNonNil formats a nil value where a value was expected. |
| [`ErrorMismatch`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ErrorMismatch) | ErrorMismatch formats a mismatch with %q. |
| [`ErrorMismatchValue`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ErrorMismatchValue) | ErrorMismatchValue formats a mismatch with %v. |
| [`ErrorWrapping`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#ErrorWrapping) | ErrorWrapping formats an error that does not wrap the expected error. |
| [`Int32Overflow`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#Int32Overflow) | Int32Overflow is one more than the largest signed 32-bit value. |
| [`NonPrintable`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#NonPrintable) | NonPrintable holds a control character. |
| [`PEMLineBreaks`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil#PEMLineBreaks) | PEMLineBreaks are the characters that PEM text adds to printable ASCII. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/internal/testutil).
This package is part of [`ocpp16messages`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
