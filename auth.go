package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	docsScope  = "https://www.googleapis.com/auth/documents"
	driveScope = "https://www.googleapis.com/auth/drive"
)

func newHTTPClient(ctx context.Context) (*http.Client, error) {
	credFile := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	if credFile == "" {
		credFile = "credentials.json"
	}

	data, err := os.ReadFile(credFile)
	if err != nil {
		return nil, fmt.Errorf("reading credentials file %s: %w", credFile, err)
	}

	config, err := google.JWTConfigFromJSON(data, docsScope, driveScope)
	if err != nil {
		return nil, fmt.Errorf("parsing credentials: %w", err)
	}

	client := config.Client(ctx)

	baseTransport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
			DualStack: false,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:  10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	if t, ok := client.Transport.(*oauth2.Transport); ok {
		t.Base = baseTransport
	} else {
		client.Transport = baseTransport
	}

	return client, nil
}
