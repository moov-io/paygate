// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package notify

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moov-io/ach"
	"github.com/moov-io/paygate/pkg/config"
	gomail "github.com/ory/mail/v3"
	"github.com/stretchr/testify/require"
)

func TestEmailSend(t *testing.T) {
	dep := spawnMailslurp(t)

	cfg := &config.Email{
		From: "noreply@moov.io",
		To: []string{
			"jane@company.com",
		},
		ConnectionURI: fmt.Sprintf("smtps://test:test@localhost:%s/?insecure_skip_verify=true", dep.SMTPPort()),
		CompanyName:   "Moov",
	}

	dialer, err := setupGoMailClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	// Enable SSL for our test container, this breaks if set for production SMTP server.
	// GMail fails to connect if we set this.
	dialer.SSL = strings.HasPrefix(cfg.ConnectionURI, "smtps://")

	msg := &Message{
		Direction: Upload,
		Filename:  "20200529-131400.ach",
		File:      ach.NewFile(),
	}

	email := &Email{cfg: cfg, dialer: dialer}
	if err := email.Info(msg); err != nil {
		t.Fatal(err)
	}
}

func TestEmail__marshalDefaultTemplate(t *testing.T) {

	f, err := ach.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "ppd-debit.ach"))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		desc      string
		msg       *Message
		firstLine string
	}{
		{"upload with hostname", &Message{Direction: Upload, File: f, Filename: "20200529-131400.ach", Hostname: "ftp.bank.com:3294"},
			"A file has been uploaded to ftp.bank.com:3294 - 20200529-131400.ach"},
		{"upload with no hostname", &Message{Direction: Upload, File: f, Filename: "20200529-131400.ach"},
			"A file has been uploaded - 20200529-131400.ach"},
		{"download with hostname", &Message{Direction: Download, File: f, Filename: "20200529-131400.ach", Hostname: "138.34.204.3"},
			"A file has been downloaded from 138.34.204.3 - 20200529-131400.ach"},
		{"download", &Message{Direction: Download, File: f, Filename: "20200529-131400.ach"},
			"A file has been downloaded - 20200529-131400.ach"},
	}

	cfg := &config.Email{
		CompanyName: "Moov",
	}

	for _, test := range tests {
		contents, err := marshalEmail(cfg, test.msg)
		if err != nil {
			t.Fatal(err)
		}

		if testing.Verbose() {
			t.Log(contents)
		}

		require.Contains(t, contents, test.firstLine, "Test: "+test.desc)
		require.Contains(t, contents, "Moov")
		require.Contains(t, contents, `Debits:  $105.00`, "Test: "+test.desc)
		require.Contains(t, contents, `Credits: $0.00`, "Test: "+test.desc)
		require.Contains(t, contents, `Batches: 1`, "Test: "+test.desc)
		require.Contains(t, contents, `Total Entries: 1`, "Test: "+test.desc)
	}
}

type recordingEmailDialer struct {
	message *gomail.Message
}

func (d *recordingEmailDialer) DialAndSend(_ context.Context, messages ...*gomail.Message) error {
	d.message = messages[0]
	return nil
}

func TestEmailCritical(t *testing.T) {
	dialer := &recordingEmailDialer{}
	email := &Email{
		cfg: &config.Email{
			From:        "noreply@moov.io",
			To:          []string{"ops@example.com"},
			CompanyName: "Moov",
		},
		dialer: dialer,
	}
	msg := &Message{Direction: Upload, Filename: "cutoff.ach", Hostname: "sftp.example.com"}

	require.NoError(t, email.Critical(msg))
	require.Equal(t, []string{"Failed to upload cutoff.ach (Moov)"}, dialer.message.GetHeader("Subject"))
	var body bytes.Buffer
	_, err := dialer.message.WriteTo(&body)
	require.NoError(t, err)
	require.Contains(t, body.String(), "The upload of cutoff.ach failed.")
	require.Contains(t, body.String(), "Server: sftp.example.com")
	require.NotContains(t, body.String(), "has been uploaded")

	require.NoError(t, email.Info(msg))
	require.Equal(t, []string{"cutoff.ach uploaded by Moov"}, dialer.message.GetHeader("Subject"))
}
