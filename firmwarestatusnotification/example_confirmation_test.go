//go:build !functional && !integration

package firmwarestatusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
)

// ExampleNewConf builds a FirmwareStatusNotification.conf message. It has no
// fields.
func ExampleNewConf() {
	conf := firmwarestatusnotification.NewConf()

	fmt.Printf("%+v\n", conf)
	// Output:
	// {}
}
