package controller

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProxyRequestsInheritCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), "log_id", "test"))
	request := GetRequest(ctx, http.MethodGet, "http://localhost/pong", nil)
	stream := GetSSERequest(ctx, http.MethodGet, "http://localhost/log", nil)
	cancel()
	assert.ErrorIs(t, request.Context().Err(), context.Canceled)
	assert.ErrorIs(t, stream.Context().Err(), context.Canceled)
}
