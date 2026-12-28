package dapr

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestLoopbackAddress(t *testing.T) {
	assert.Equal(t, "127.0.0.1:6481", LoopbackAddress(6481))
}

func TestLoopbackAddressFromString(t *testing.T) {
	addr, err := LoopbackAddressFromString(":6481")
	assert.NoError(t, err)
	assert.Equal(t, "127.0.0.1:6481", addr)

	_, err = LoopbackAddressFromString("not-an-address")
	assert.Error(t, err)
}

func TestAppAPITokenConfigured(t *testing.T) {
	t.Setenv("APP_API_TOKEN", "secret")
	assert.True(t, AppAPITokenConfigured())

	t.Setenv("APP_API_TOKEN", "")
	assert.False(t, AppAPITokenConfigured())
}

func TestAppAPITokenUnaryInterceptor(t *testing.T) {
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "ok", nil
	}
	info := &grpc.UnaryServerInfo{FullMethod: "/dapr.AppCallback/OnInvoke"}

	t.Run("refuses a call without the app API token", func(t *testing.T) {
		t.Setenv("APP_API_TOKEN", "secret")
		_, err := AppAPITokenUnaryInterceptor(context.Background(), nil, info, handler)
		assert.Error(t, err)
		assert.Equal(t, codes.Unauthenticated, status.Code(err))
	})

	t.Run("refuses a call with a wrong token", func(t *testing.T) {
		t.Setenv("APP_API_TOKEN", "secret")
		md := metadata.Pairs(daprAppAPITokenHeader, "wrong")
		ctx := metadata.NewIncomingContext(context.Background(), md)
		_, err := AppAPITokenUnaryInterceptor(ctx, nil, info, handler)
		assert.Error(t, err)
		assert.Equal(t, codes.Unauthenticated, status.Code(err))
	})

	t.Run("accepts a call with the correct token", func(t *testing.T) {
		t.Setenv("APP_API_TOKEN", "secret")
		md := metadata.Pairs(daprAppAPITokenHeader, "secret")
		ctx := metadata.NewIncomingContext(context.Background(), md)
		res, err := AppAPITokenUnaryInterceptor(ctx, nil, info, handler)
		assert.NoError(t, err)
		assert.Equal(t, "ok", res)
	})

	t.Run("allows calls when APP_API_TOKEN is not configured", func(t *testing.T) {
		t.Setenv("APP_API_TOKEN", "")
		_, err := AppAPITokenUnaryInterceptor(context.Background(), nil, info, handler)
		assert.NoError(t, err)
	})
}
