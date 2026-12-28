//go:build !functional && !integration

package diagnosticsstatusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
)

// ExampleNewConf builds a DiagnosticsStatusNotification.conf message. It has
// no fields.
func ExampleNewConf() {
	conf := diagnosticsstatusnotification.NewConf()

	fmt.Printf("%+v\n", conf)
	// Output:
	// {}
}
