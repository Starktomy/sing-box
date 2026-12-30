package v2raygrpc

import (
	"context"
	"net"
	"net/netip"
	"testing"

	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
)

type captureGRPCHandler struct {
	gotSource M.Socksaddr
	gotConn   net.Conn
}

func (h *captureGRPCHandler) NewConnectionEx(_ context.Context, conn net.Conn, source M.Socksaddr, _ M.Socksaddr, onClose N.CloseHandlerFunc) {
	h.gotSource = source
	h.gotConn = conn
	if onClose != nil {
		onClose(nil)
	}
}

type fakeTunServer struct {
	grpc.ServerStream
	ctx context.Context
}

func (f *fakeTunServer) Context() context.Context { return f.ctx }
func (f *fakeTunServer) Send(*Hunk) error         { return nil }
func (f *fakeTunServer) Recv() (*Hunk, error)     { return nil, net.ErrClosed }

func TestServerTunIgnoresXForwardedFor(t *testing.T) {
	handler := &captureGRPCHandler{}
	srv := &Server{
		ctx:     context.Background(),
		logger:  logger.NOP(),
		handler: handler,
	}

	ctx := peer.NewContext(context.Background(), &peer.Peer{
		Addr: &net.TCPAddr{IP: net.ParseIP("198.51.100.10"), Port: 55125},
	})
	ctx = metadata.NewIncomingContext(ctx, metadata.Pairs("x-forwarded-for", "203.0.113.99"))

	if err := srv.Tun(&fakeTunServer{ctx: ctx}); err != nil {
		t.Fatalf("Tun() error = %v", err)
	}

	want := netip.MustParseAddr("198.51.100.10")
	if handler.gotSource.Addr != want {
		t.Fatalf("source.Addr = %v, want %v", handler.gotSource.Addr, want)
	}
	if handler.gotConn == nil || M.SocksaddrFromNet(handler.gotConn.RemoteAddr()).Addr != want {
		t.Fatalf("conn.RemoteAddr() = %v, want %v", handler.gotConn.RemoteAddr(), want)
	}
}
