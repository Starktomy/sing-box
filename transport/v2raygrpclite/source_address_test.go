package v2raygrpclite

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

type captureGRPCLiteHandler struct {
	gotSource M.Socksaddr
	gotConn   net.Conn
}

func (h *captureGRPCLiteHandler) NewConnectionEx(_ context.Context, conn net.Conn, source M.Socksaddr, _ M.Socksaddr, onClose N.CloseHandlerFunc) {
	h.gotSource = source
	h.gotConn = conn
	if onClose != nil {
		onClose(nil)
	}
}

func TestServerGRPCLiteIgnoresXForwardedFor(t *testing.T) {
	handler := &captureGRPCLiteHandler{}
	srv := &Server{
		logger:  logger.NOP(),
		handler: handler,
		path:    "/GunService/Tun",
	}

	req := httptest.NewRequest(http.MethodPost, "http://example.com/GunService/Tun", io.NopCloser(strings.NewReader("")))
	req.RemoteAddr = "198.51.100.9:55124"
	req.Header.Set("Content-Type", "application/grpc")
	req.Header.Set("X-Forwarded-For", "203.0.113.99")

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	want := netip.MustParseAddr("198.51.100.9")
	if handler.gotSource.Addr != want {
		t.Fatalf("source.Addr = %v, want %v", handler.gotSource.Addr, want)
	}
	if handler.gotConn == nil || M.SocksaddrFromNet(handler.gotConn.RemoteAddr()).Addr != want {
		t.Fatalf("conn.RemoteAddr() = %v, want %v", handler.gotConn.RemoteAddr(), want)
	}
}
