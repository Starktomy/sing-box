package v2raywebsocket

import (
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
	"github.com/sagernet/ws"
)

type captureWSHandler struct {
	done      chan struct{}
	gotSource M.Socksaddr
	gotConn   net.Conn
}

func (h *captureWSHandler) NewConnectionEx(_ context.Context, conn net.Conn, source M.Socksaddr, _ M.Socksaddr, _ N.CloseHandlerFunc) {
	h.gotSource = source
	h.gotConn = conn
	_ = conn.Close()
	close(h.done)
}

func TestServerWebsocketIgnoresXForwardedFor(t *testing.T) {
	handler := &captureWSHandler{done: make(chan struct{})}
	srv, err := NewServer(context.Background(), logger.NOP(), option.V2RayWebsocketOptions{Path: "/ws"}, nil, handler)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.httpServer.Handler)
	defer ts.Close()

	dialer := ws.Dialer{
		Header: ws.HandshakeHeaderHTTP(http.Header{"X-Forwarded-For": []string{"203.0.113.99"}}),
	}
	wsURL := "ws" + ts.URL[len("http"):] + "/ws"
	conn, _, _, err := dialer.Dial(context.Background(), wsURL)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	<-handler.done

	want := netip.MustParseAddr("127.0.0.1")
	if handler.gotSource.Addr != want {
		t.Fatalf("source.Addr = %v, want %v", handler.gotSource.Addr, want)
	}
	if handler.gotConn == nil || M.SocksaddrFromNet(handler.gotConn.RemoteAddr()).Addr != want {
		t.Fatalf("conn.RemoteAddr() = %v, want %v", handler.gotConn.RemoteAddr(), want)
	}
}
