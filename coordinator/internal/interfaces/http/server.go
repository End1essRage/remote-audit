package http

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/end1essrage/remote-bash-svc/helpers/logger"
)

type Server struct {
	name string
	addr string
	lis  net.Listener
	srv  *http.Server
	done chan struct{}
}

func NewServer(name, addr string, handler http.Handler) (*Server, error) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("http[%s]: listen %s: %w", name, addr, err)
	}

	return &Server{
		name: name,
		addr: lis.Addr().String(),
		lis:  lis,
		srv: &http.Server{
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		done: make(chan struct{}),
	}, nil
}

func (s *Server) Addr() string          { return s.addr }
func (s *Server) Done() <-chan struct{} { return s.done }

func (s *Server) Start() {
	l := logger.Log("http", "Start").WithField("server", s.name).WithField("addr", s.addr)
	l.Info("listening")

	go func() {
		defer close(s.done)
		err := s.srv.Serve(s.lis)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			l.WithError(err).Warn("Serve returned")
		}
	}()
}

func (s *Server) Stop(ctx context.Context) error {
	l := logger.Log("http", "Stop").WithField("server", s.name)
	if err := s.srv.Shutdown(ctx); err != nil {
		l.WithError(err).Warn("graceful shutdown failed")
		_ = s.srv.Close()
	} else {
		l.Info("server gracefuly stoped")
	}

	select {
	case <-s.done:
	case <-time.After(5 * time.Second):
		l.Warn("Serve goroutine didn't exit in time")
	}

	return nil
}
