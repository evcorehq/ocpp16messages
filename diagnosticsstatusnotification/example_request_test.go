//go:build !functional && !integration

package diagnosticsstatusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/diagnosticsstatusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// ExampleNewReq builds a DiagnosticsStatusNotification.req message with status
// Uploaded.
func ExampleNewReq() {
	req, err := diagnosticsstatusnotification.NewReq(
		diagnosticsstatusnotification.ReqFields{
			Status: types.DiagnosticsStatusUploaded,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", req.Status())
	// Output:
	// status: Uploaded
}

// ExampleNewReq_invalidStatus shows the error for a status that is not a value
// of DiagnosticsStatus. Use [types.ParseDiagnosticsStatus] to turn text into a
// DiagnosticsStatus.
func ExampleNewReq_invalidStatus() {
	_, err := diagnosticsstatusnotification.NewReq(
		diagnosticsstatusnotification.ReqFields{
			Status: "Invalid",
		},
	)

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// status 7.24
}
