package servers

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"

	"github.com/katuva/wallet/config"
	"github.com/katuva/wallet/dpk/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// grpcTLS returns the server option for the gRPC port's TLS, or none when no
// certificate is configured (plaintext, for local runs only).
func grpcTLS(cfg *config.Config) ([]grpc.ServerOption, error) {
	if cfg.GrpcTLSCert == "" && cfg.GrpcTLSKey == "" {
		if cfg.GrpcTLSClientCA != "" {
			return nil, errors.New("GRPC_TLS_CLIENT_CA is set but GRPC_TLS_CERT and GRPC_TLS_KEY are not")
		}
		logger.WarningLog.Println("gRPC TLS is off: the gRPC port is plaintext and accepts any caller; set GRPC_TLS_CERT, GRPC_TLS_KEY and GRPC_TLS_CLIENT_CA outside local runs")
		return nil, nil
	}
	if cfg.GrpcTLSCert == "" || cfg.GrpcTLSKey == "" {
		return nil, errors.New("GRPC_TLS_CERT and GRPC_TLS_KEY must be set together")
	}

	cert, err := tls.LoadX509KeyPair(cfg.GrpcTLSCert, cfg.GrpcTLSKey)
	if err != nil {
		return nil, fmt.Errorf("gRPC TLS certificate: %w", err)
	}
	tlsCfg := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13}

	if cfg.GrpcTLSClientCA == "" {
		logger.WarningLog.Println("gRPC TLS is on without GRPC_TLS_CLIENT_CA: the link is encrypted but any caller is accepted")
	} else {
		pem, err := os.ReadFile(cfg.GrpcTLSClientCA)
		if err != nil {
			return nil, fmt.Errorf("gRPC TLS client CA: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("gRPC TLS client CA %s holds no PEM certificate", cfg.GrpcTLSClientCA)
		}
		tlsCfg.ClientCAs = pool
		tlsCfg.ClientAuth = tls.RequireAndVerifyClientCert
		logger.InfoLog.Println("gRPC mutual TLS is on: only callers with a certificate from the client CA are accepted")
	}
	return []grpc.ServerOption{grpc.Creds(credentials.NewTLS(tlsCfg))}, nil
}
