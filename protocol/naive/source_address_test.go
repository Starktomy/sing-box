package naive

import (
	"context"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/common/listener"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing/common/auth"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

type captureNaiveRouter struct {
	adapter.ConnectionRouterEx
	gotMetadata adapter.InboundContext
	gotConn     net.Conn
}

func (r *captureNaiveRouter) RouteConnectionEx(_ context.Context, conn net.Conn, metadata adapter.InboundContext, onClose N.CloseHandlerFunc) {
	r.gotMetadata = metadata
	r.gotConn = conn
	if onClose != nil {
		onClose(nil)
	}
}

func TestNaiveServeHTTPIgnoresXForwardedFor(t *testing.T) {
	router := &captureNaiveRouter{}
	in := &Inbound{
		Adapter: inbound.NewAdapter(C.TypeNaive, "naive-in"),
		router:  router,
		logger:  logger.NOP(),
		listener: listener.New(listener.Options{
			Context: context.Background(),
			Logger:  logger.NOP(),
		}),
		authenticator: auth.NewAuthenticator([]auth.User{{Username: "alice", Password: "secret"}}),
	}

	req := httptest.NewRequest(http.MethodConnect, "https://example.com:443", io.NopCloser(strings.NewReader("")))
	req.Host = "example.com:443"
	req.RemoteAddr = "198.51.100.7:44321"
	req.Header.Set("Padding", "1234")
	req.Header.Set("X-Forwarded-For", "203.0.113.99")
	req.Header.Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("alice:secret")))

	rec := httptest.NewRecorder()
	in.ServeHTTP(rec, req)

	want := netip.MustParseAddr("198.51.100.7")
	if router.gotMetadata.Source.Addr != want {
		t.Fatalf("metadata.Source.Addr = %v, want %v", router.gotMetadata.Source.Addr, want)
	}
	if router.gotConn == nil || M.SocksaddrFromNet(router.gotConn.RemoteAddr()).Addr != want {
		t.Fatalf("conn.RemoteAddr() = %v, want %v", router.gotConn.RemoteAddr(), want)
	}
}
