package integration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"mes/edge-go/internal/integration"
)

func TestSignWebhookPayload(t *testing.T) {
	sig1 := integration.SignWebhookPayload("secret-123", []byte(`{"event":"system.ping"}`))
	sig2 := integration.SignWebhookPayload("secret-123", []byte(`{"event":"system.ping"}`))
	sig3 := integration.SignWebhookPayload("other-secret", []byte(`{"event":"system.ping"}`))

	assert.Len(t, sig1, 64)
	assert.Equal(t, sig1, sig2)
	assert.NotEqual(t, sig1, sig3)
}
