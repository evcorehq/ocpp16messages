# heartbeat

```go
import "github.com/evcorehq/ocpp16messages/heartbeat"
```

Package heartbeat implements the Open Charge Point Protocol (OCPP) 1.6 Heartbeat
message for EV charging.

The request goes from the Charge Point to the Central System. It shows that the
Charge Point is alive, and asks for the current time.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/heartbeat#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/heartbeat#hdr-Messages)

## Example

ExampleNewConf builds a Heartbeat.conf message. NewDateTime accepts an offset
and stores the time in UTC.

```go
currentTime, err := types.NewDateTime("2025-01-02T16:00:00+01:00")
if err != nil {
    fmt.Println(err)

    return
}

conf := heartbeat.NewConf(heartbeat.ConfFields{CurrentTime: currentTime})

fmt.Println("currentTime:", conf.CurrentTime())
```

Output:

```text
currentTime: 2025-01-02T15:00:00Z
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CurrentTime` | `types.DateTime` | CurrentTime is currentTime, dateTime, 1..1. Spec: "Required. This contains the current time of the Central System." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/heartbeat#Conf) | Conf is the OCPP 1.6 Heartbeat.conf message, sent by the Central System to the Charge Point in response to a Heartbeat.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/heartbeat#NewConf) | NewConf returns the Heartbeat.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/heartbeat#ConfFields) | ConfFields holds the fields of a Heartbeat.conf message (section 6.30). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/heartbeat#Req) | Req is the OCPP 1.6 Heartbeat.req message, sent by the Charge Point to the Central System. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/heartbeat#NewReq) | NewReq returns the Heartbeat.req message. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/heartbeat).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
