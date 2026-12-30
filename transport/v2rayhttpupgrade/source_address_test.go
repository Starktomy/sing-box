package v2rayhttpupgrade

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

type captureHTTPUpgradeHandler struct {
	done      chan struct{}
	gotSource M.Socksaddr
	gotConn   net.Conn
}

func (h *captureHTTPUpgradeHandler) NewConnectionEx(_ context.Context, conn net.Conn, source M.Socksaddr, _ M.Socksaddr, _ N.CloseHandlerFunc) {
	h.gotSource = source
	h.gotConn = conn
	_ = conn.Close()
	close(h.done)
}

func TestServerHTTPUpgradeIgnoresXForwardedFor(t *testing.T) {
	handler := &captureHTTPUpgradeHandler{done: make(chan struct{})}
	srv, err := NewServer(context.Background(), logger.NOP(), option.V2RayHTTPUpgradeOptions{Path: "/up"}, nil, handler)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.httpServer.Handler)
	defer ts.Close()

	conn, err := net.Dial("tcp", ts.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	req, err := http.NewRequest(http.MethodGet, ts.URL+"/up", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Connection", "upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("X-Forwarded-For", "203.0.113.99")
	if err := req.Write(conn); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	<-handler.done

	want := netip.MustParseAddr("127.0.0.1")
	if handler.gotSource.Addr != want {
		t.Fatalf("source.Addr = %v, want %v", handler.gotSource.Addr, want)
	}
	if handler.gotConn == nil || M.SocksaddrFromNet(handler.gotConn.RemoteAddr()).Addr != want {
		t.Fatalf("conn.RemoteAddr() = %v, want %v", handler.gotConn.RemoteAddr(), want)
	}
}
