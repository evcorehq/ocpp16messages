//go:build !functional && !integration

package ocpp16messages_test

import (
	"fmt"

	"github.com/evcorehq/ocpp16messages/authorize"
	"github.com/evcorehq/ocpp16messages/statusnotification"
	types "github.com/evcorehq/ocpp16types"
)

// Example builds an Authorize.req, and shows the error of a message that
// breaks a rule. Every message package works in this way: build each field
// with its constructor in ocpp16types, then the message.
func Example() {
	idTag, err := types.NewCiString20Type("RFID-ABC123")
	if err != nil {
		fmt.Println(err)

		return
	}

	request := authorize.NewReq(authorize.ReqFields{
		IdTag: types.NewIdToken(idTag),
	})
	fmt.Println("idTag:", request.IdTag())

	// A status that the spec does not list. The error names each field that
	// breaks a rule, and the section that states the rule.
	const connector = 1

	connectorId, err := types.NewInteger(connector)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = statusnotification.NewReq(statusnotification.ReqFields{
		ConnectorId:     connectorId,
		ErrorCode:       types.ChargePointErrorCodeNoError,
		Info:            nil,
		Status:          types.ChargePointStatus("Broken"),
		Timestamp:       nil,
		VendorId:        nil,
		VendorErrorCode: nil,
	})
	fmt.Println(err)
	// Output:
	// idTag: RFID-ABC123
	// status: invalid value (6 bytes): not a value of the ChargePointStatus enumeration (ChargePointStatus, OCPP 1.6 section 7.7)
}
