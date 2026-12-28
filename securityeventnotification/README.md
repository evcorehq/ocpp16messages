# securityeventnotification

```go
import "github.com/evcorehq/ocpp16messages/securityeventnotification"
```

Package securityeventnotification implements the SecurityEventNotification
messages of the OCPP 1.6 Security Whitepaper, "Improved security for OCPP
1.6-J", Edition 4.

The request goes from the Charge Point to the Central System. It reports a
security event.

The package reference also explains:

- [Use case](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#hdr-Use_case)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#hdr-Messages)

## Example

ExampleNewConf builds a SecurityEventNotification.conf message. It has no
fields.

```go
msg := securityeventnotification.NewConf()

fmt.Printf("%+v\n", msg)
```

Output:

```text
{}
```

## ReqFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Type` | `string` | Type is type, string\[50\], 1..1. Spec: "Required. Type of the security event (See list of currently known security events)" |
| `Timestamp` | `types.DateTime` | Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Date and time at which the event occurred." |
| `TechInfo` | `*string` | TechInfo is techInfo, string\[0..255\], 0..1. Spec: "Additional information about the occurred security event." Set it to nil to leave the field absent. |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#Conf) | Conf is the SecurityEventNotification.conf message of the OCPP 1.6 Security Whitepaper, sent by the Central System to the Charge Point in response to a SecurityEventNotification.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#NewConf) | NewConf returns the SecurityEventNotification.conf message. |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#Req) | Req is the SecurityEventNotification.req message of the OCPP 1.6 Security Whitepaper, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#NewReq) | NewReq returns the SecurityEventNotification.req message with the given fields. |
| [`ReqFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#ReqFields) | ReqFields holds the fields of a SecurityEventNotification.req message (Security Whitepaper section 5.15). |
| [`EventFirmwareUpdated`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventFirmwareUpdated) | EventFirmwareUpdated is the security event FirmwareUpdated: "The Charge Point firmware is updated". |
| [`EventFailedToAuthenticateAtCentralSystem`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventFailedToAuthenticateAtCentralSystem) | EventFailedToAuthenticateAtCentralSystem is the security event FailedToAuthenticateAtCentralSystem: "The authentication credentials provided by the Charge Point were rejected by the Central System". |
| [`EventCentralSystemFailedToAuthenticate`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventCentralSystemFailedToAuthenticate) | EventCentralSystemFailedToAuthenticate is the security event CentralSystemFailedToAuthenticate: "The authentication credentials provided by the Central System were rejected by the Charge Point". |
| [`EventSettingSystemTime`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventSettingSystemTime) | EventSettingSystemTime is the security event SettingSystemTime: "The system time on the Charge Point was changed". |
| [`EventStartupOfTheDevice`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventStartupOfTheDevice) | EventStartupOfTheDevice is the security event StartupOfTheDevice: "The Charge Point has booted". |
| [`EventResetOrReboot`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventResetOrReboot) | EventResetOrReboot is the security event ResetOrReboot: "The Charge Point was rebooted or reset". |
| [`EventSecurityLogWasCleared`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventSecurityLogWasCleared) | EventSecurityLogWasCleared is the security event SecurityLogWasCleared: "The security log was cleared". |
| [`EventReconfigurationOfSecurityParameters`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventReconfigurationOfSecurityParameters) | EventReconfigurationOfSecurityParameters is the security event ReconfigurationOfSecurityParameters: "Security parameters, such as keys or the security profile used, were changed". |
| [`EventMemoryExhaustion`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventMemoryExhaustion) | EventMemoryExhaustion is the security event MemoryExhaustion: "The Flash or RAM memory of the Charge Point is getting full". |
| [`EventInvalidMessages`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventInvalidMessages) | EventInvalidMessages is the security event InvalidMessages: "The Charge Point has received messages that are not valid OCPP messages, if signed messages, signage invalid/incorrect". |
| [`EventAttemptedReplayAttacks`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventAttemptedReplayAttacks) | EventAttemptedReplayAttacks is the security event AttemptedReplayAttacks: "The Charge Point has received a replayed message (other than the Central System trying to resend a message because it there was for example a network problem)". |
| [`EventTamperDetectionActivated`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventTamperDetectionActivated) | EventTamperDetectionActivated is the security event TamperDetectionActivated: "The physical tamper detection sensor was triggered". |
| [`EventInvalidFirmwareSignature`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventInvalidFirmwareSignature) | EventInvalidFirmwareSignature is the security event InvalidFirmwareSignature: "The firmware signature is not valid". |
| [`EventInvalidFirmwareSigningCertificate`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventInvalidFirmwareSigningCertificate) | EventInvalidFirmwareSigningCertificate is the security event InvalidFirmwareSigningCertificate: "The certificate used to verify the firmware signature is not valid". |
| [`EventInvalidCentralSystemCertificate`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventInvalidCentralSystemCertificate) | EventInvalidCentralSystemCertificate is the security event InvalidCentralSystemCertificate: "The certificate that the Central System uses was not valid or could not be verified". |
| [`EventInvalidChargePointCertificate`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventInvalidChargePointCertificate) | EventInvalidChargePointCertificate is the security event InvalidChargePointCertificate: "The certificate sent to the Charge Point using the SignCertificate.conf message is not a valid certificate". |
| [`EventInvalidTLSVersion`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventInvalidTLSVersion) | EventInvalidTLSVersion is the security event InvalidTLSVersion: "The TLS version used by the Central System is lower than 1.2 and is not allowed by the security specification". |
| [`EventInvalidTLSCipherSuite`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventInvalidTLSCipherSuite) | EventInvalidTLSCipherSuite is the security event InvalidTLSCipherSuite: "The Central System did only allow connections using TLS cipher suites that are not allowed by the security specification". |
| [`EventMaintenanceLoginAccepted`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventMaintenanceLoginAccepted) | EventMaintenanceLoginAccepted is the security event MaintenanceLoginAccepted: "Successful login to the local maintenance interface. |
| [`EventMaintenanceLoginFailed`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventMaintenanceLoginFailed) | EventMaintenanceLoginFailed is the security event MaintenanceLoginFailed: "Failed login attempt to the local maintenance interface. |
| [`EventDiscardedRenewedClientCertificate`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification#EventDiscardedRenewedClientCertificate) | EventDiscardedRenewedClientCertificate is the security event DiscardedRenewedClientCertificate: "The Charge Point discarded the renewed client certificate, because it was unable to successfully establish a connection using it.". |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/securityeventnotification).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
