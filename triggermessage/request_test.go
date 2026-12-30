//go:build !functional && !integration

package triggermessage_test

import (
	"testing"

	"github.com/evcorehq/ocpp16messages/internal/testutil"
	"github.com/evcorehq/ocpp16messages/triggermessage"
	types "github.com/evcorehq/ocpp16types"
)

const (
	testConnectorId  = 1
	testChanged      = 2
	chargePoint      = 0
	invalidConnector = -1
	invalid          = "Invalid"
)

// A change to the pointer the caller passed in, or to the pointer the
// accessor returned, does not change the message.
func TestNewReq(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(testConnectorId)
	fields := triggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerStatusNotification,
		ConnectorId:      &connectorId,
	}

	req, err := triggermessage.NewReq(fields)
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	*fields.ConnectorId = testutil.Integer(testChanged)
	*req.ConnectorId() = testutil.Integer(testChanged)

	if got := req.ConnectorId().Value(); got != testConnectorId {
		t.Errorf(testutil.ErrorMismatchValue, testConnectorId, got)
	}

	want := types.MessageTriggerStatusNotification
	if req.RequestedMessage() != want {
		t.Errorf(testutil.ErrorMismatch, want, req.RequestedMessage())
	}
}

func TestNewReq_WithoutConnectorId(t *testing.T) {
	t.Parallel()

	req, err := triggermessage.NewReq(triggermessage.ReqFields{
		RequestedMessage: types.MessageTriggerHeartbeat,
		ConnectorId:      nil,
	})
	if err != nil {
		t.Fatalf(testutil.ErrorUnexpectedError, err)
	}

	if req.ConnectorId() != nil {
		t.Errorf("ConnectorId() = %v, want nil", req.ConnectorId())
	}
}

// connectorId 0 is the Charge Point itself. Section 5.17 allows it for a
// StatusNotification only; section 6.51 requires connectorId > 0.
func TestNewReq_ConnectorId(t *testing.T) {
	t.Parallel()

	status := types.MessageTriggerStatusNotification

	err := newReqError(status, chargePoint)
	if err != nil {
		t.Errorf(testutil.ErrorUnexpectedError, err)
	}

	for _, err = range []error{
		newReqError(status, invalidConnector),
		newReqError(types.MessageTriggerMeterValues, chargePoint),
	} {
		testutil.AssertFields(t, err, types.ErrInvalidValue, "connectorId")
	}
}

// newReqError returns the error of NewReq for the fields.
func newReqError(trigger types.MessageTrigger, connectorId int) error {
	id := testutil.Integer(connectorId)

	_, err := triggermessage.NewReq(triggermessage.ReqFields{
		RequestedMessage: trigger,
		ConnectorId:      &id,
	})

	return err //nolint:wrapcheck // The test looks at this error.
}

// NewReq reports every rule that the fields break: section 6.51 requires
// connectorId > 0.
func TestNewReq_Errors(t *testing.T) {
	t.Parallel()

	connectorId := testutil.Integer(invalidConnector)

	_, err := triggermessage.NewReq(triggermessage.ReqFields{
		RequestedMessage: invalid,
		ConnectorId:      &connectorId,
	})

	testutil.AssertFields(
		t, err, types.ErrInvalidValue, "requestedMessage", "connectorId",
	)
}

func TestNewReq_EmptyRequestedMessage(t *testing.T) {
	t.Parallel()

	_, err := triggermessage.NewReq(triggermessage.ReqFields{
		RequestedMessage: "",
		ConnectorId:      nil,
	})

	testutil.AssertFields(t, err, types.ErrEmptyValue, "requestedMessage")
}
