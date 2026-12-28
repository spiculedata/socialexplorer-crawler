// Package dapr provides Dapr-related functionality
package dapr

import (
	"context"
	"crypto/subtle"
	"fmt"
	"net"
	"os"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// daprAppAPITokenHeader is the metadata key the Dapr sidecar uses to forward
// the app API token to this service when APP_API_TOKEN is configured on both
// the sidecar and the application.
const daprAppAPITokenHeader = "dapr-app-api-token"

// LoopbackAddress returns a loopback bind address for the given port.
//
// The Dapr sidecar and the application share a network namespace, so the app
// server only ever needs to accept connections from the local sidecar.
// Binding to all interfaces instead would expose an unauthenticated control
// plane (job scheduling, job deletion, crawl triggering) to any host or pod
// that can reach the machine.
func LoopbackAddress(port int) string {
	return net.JoinHostPort("127.0.0.1", fmt.Sprintf("%d", port))
}

// LoopbackAddressFromString rewrites an existing bind address so it only
// listens on the loopback interface. It accepts the "appPort" strings used by
// the Dapr service helpers, e.g. ":6481".
func LoopbackAddressFromString(addr string) (string, error) {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("invalid Dapr app address %q: %w", addr, err)
	}
	return net.JoinHostPort("127.0.0.1", port), nil
}

// AppAPITokenConfigured reports whether the APP_API_TOKEN environment
// variable is set to a non-empty value. When it is, every inbound Dapr call
// must carry the matching dapr-app-api-token metadata.
func AppAPITokenConfigured() bool {
	return os.Getenv("APP_API_TOKEN") != ""
}

// AppAPITokenUnaryInterceptor is a gRPC unary interceptor that verifies the
// Dapr app API token. When APP_API_TOKEN is configured, requests without the
// matching dapr-app-api-token metadata are rejected with Unauthenticated.
// When it is not configured, calls are allowed (and the operator is warned at
// startup), so deployments that have not opted into the token yet keep
// working; binding the listeners to loopback still protects them from the
// network.
func AppAPITokenUnaryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	expected := os.Getenv("APP_API_TOKEN")
	if expected != "" {
		token := ""
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if vals := md.Get(daprAppAPITokenHeader); len(vals) > 0 {
				token = vals[0]
			}
		}
		if subtle.ConstantTimeCompare([]byte(token), []byte(expected)) != 1 {
			log.Warn().
				Str("method", info.FullMethod).
				Msg("Rejected request with missing or invalid app API token")
			return nil, status.Errorf(codes.Unauthenticated, "missing or invalid app API token")
		}
	}
	return handler(ctx, req)
}
