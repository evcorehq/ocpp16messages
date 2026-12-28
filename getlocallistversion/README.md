# getlocallistversion

```go
import "github.com/evcorehq/ocpp16messages/getlocallistversion"
```

Package getlocallistversion implements the Open Charge Point Protocol (OCPP) 1.6
GetLocalListVersion message for EV charging.

The request goes from the Central System to the Charge Point. It asks for the
version of the Local Authorization List.

The package reference also explains:

- [Handling Rules](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlocallistversion#hdr-Handling_Rules)
- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlocallistversion#hdr-Messages)

## Example

ExampleNewConf builds a GetLocalListVersion.conf message with the version of the
local authorization list.

```go
package getlocallistversion_test

import (
    "fmt"

    "github.com/evcorehq/ocpp16messages/getlocallistversion"
    types "github.com/evcorehq/ocpp16types"
)

const exampleListVersion = 5

// ExampleNewConf builds a GetLocalListVersion.conf message with the version
// of the local authorization list.
func ExampleNewConf() {
    listVersion, err := types.NewInteger(exampleListVersion)
    if err != nil {
        fmt.Println(err)

        return
    }

    conf := getlocallistversion.NewConf(getlocallistversion.ConfFields{
        ListVersion: listVersion,
    })

    fmt.Println("listVersion:", conf.ListVersion())

}
```

Output:

```text
listVersion: 5
```

## ConfFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ListVersion` | `types.Integer` | ListVersion is listVersion, integer, 1..1. Spec: "Required. This contains the current version number of the local authorization list in the Charge Point." |

## Reference

| Name | What it is |
| --- | --- |
| [`Conf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlocallistversion#Conf) | Conf is the OCPP 1.6 GetLocalListVersion.conf message, sent by the Charge Point to the Central System in response to a GetLocalListVersion.req message. |
| [`NewConf`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlocallistversion#NewConf) | NewConf returns the GetLocalListVersion.conf message with the given fields. |
| [`ConfFields`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlocallistversion#ConfFields) | ConfFields holds the fields of a GetLocalListVersion.conf message (section 6.28). |
| [`Req`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlocallistversion#Req) | Req is the OCPP 1.6 GetLocalListVersion.req message, sent by the Central System to the Charge Point. |
| [`NewReq`](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlocallistversion#NewReq) | NewReq returns the GetLocalListVersion.req message. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages/getlocallistversion).
This package is part of [`ocpp16messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `pkgreadme`._
