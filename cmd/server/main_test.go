// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/moov-io/base/admin"
	moovcustomers "github.com/moov-io/customers/pkg/client"
	"github.com/moov-io/paygate/pkg/config"
	"github.com/moov-io/paygate/pkg/customers"
	"github.com/moov-io/paygate/pkg/customers/accounts"
)

func TestMain__readConfig(t *testing.T) {
	cfg, err := readConfig(filepath.Join("..", "..", "examples", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg == nil {
		t.Fatal("expected Config, got nil")
	}
}

func TestMain__readConfigMissing(t *testing.T) {
	cfg, err := readConfig(filepath.Join("..", "..", "examples", "does-not-exist.yaml"))
	if err == nil {
		t.Fatal("expected error for a missing config file")
	}
	if cfg != nil {
		t.Fatal("expected nil Config for a missing config file")
	}
}

func TestMain__validateTemplate(t *testing.T) {
	cfg := config.ODFI{
		RoutingNumber: "987654320",
		Cutoffs: config.Cutoffs{
			Timezone: "America/New_York",
			Windows:  []string{"16:30"},
		},
	}
	if err := validateTemplate(cfg); err != nil {
		t.Fatal(err)
	}

	cfg.OutboundFilenameTemplate = "{{ blah }" // invalid
	if err := validateTemplate(cfg); err == nil {
		t.Fatal("expected error")
	}

	cfg.OutboundFilenameTemplate = "{{ \"\" }}"
	if err := validateTemplate(cfg); err == nil {
		t.Fatal("expected error")
	} else {
		if !strings.Contains(err.Error(), "empty filename rendered") {
			t.Error(err)
		}
	}
}

func TestMain__microDepositHealthChecksAccountDecryption(t *testing.T) {
	cfg := &config.Config{
		Validation: config.Validation{MicroDeposits: &config.MicroDeposits{
			Source: config.Source{Organization: "org", CustomerID: "customer", AccountID: "account"},
		}},
	}
	client := &customers.MockClient{
		Customers: []*moovcustomers.Customer{{CustomerID: "customer", Status: moovcustomers.CUSTOMERSTATUS_VERIFIED}},
		Accounts: map[string]*moovcustomers.Account{
			"account": {AccountID: "account", Status: moovcustomers.ACCOUNTSTATUS_VALIDATED},
		},
	}
	for _, tt := range []struct {
		name       string
		decryptErr error
		wantStatus int
	}{
		{"decrypts", nil, http.StatusOK},
		{"decryption fails", errors.New("decryption failed"), http.StatusBadRequest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc := admin.NewServer("127.0.0.1:0")
			registerMicroDepositHealth(cfg, client, &accounts.MockDecryptor{Number: "123456789", Err: tt.decryptErr}, svc)
			serveErr := make(chan error, 1)
			go func() { serveErr <- svc.Listen() }()
			t.Cleanup(func() {
				svc.Shutdown()
				if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
					t.Errorf("serve admin endpoint: %v", err)
				}
			})

			httpClient := &http.Client{Timeout: 5 * time.Second}
			resp, err := httpClient.Get("http://" + svc.BindAddr() + "/live")
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("GET /live returned %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}
