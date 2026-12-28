//go:build !functional && !integration

package firmwarestatusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/firmwarestatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a FirmwareStatusNotification.req message with status
// Installed.
func ExampleNewReq() {
	req, err := firmwarestatusnotification.NewReq(
		firmwarestatusnotification.ReqFields{
			Status: types.FirmwareStatusInstalled,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", req.Status())
	// Output:
	// status: Installed
}

// ExampleNewReq_invalidStatus shows the error for a status that is not a value
// of FirmwareStatus. Use [types.ParseFirmwareStatus] to turn text into a
// FirmwareStatus.
func ExampleNewReq_invalidStatus() {
	_, err := firmwarestatusnotification.NewReq(
		firmwarestatusnotification.ReqFields{
			Status: "Invalid",
		},
	)

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.25
}
