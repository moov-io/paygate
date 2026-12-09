// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package notify

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/moov-io/base/docker"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/ory/dockertest/v4"
)

type mailslurpDeployment struct {
	container dockertest.Resource
}

func (dep *mailslurpDeployment) SMTPPort() string {
	return dep.container.GetPort("1025/tcp")
}

func spawnMailslurp(t *testing.T) *mailslurpDeployment {
	if testing.Short() || !docker.Enabled() {
		t.Skip("skipping docker test")
	}

	// The pool and container are removed when the test finishes.
	pool := dockertest.NewPoolT(t, "")

	smtpPort := network.MustParsePort("1025/tcp")
	resource, err := pool.Run(t.Context(), "oryd/mailslurper",
		dockertest.WithTag("latest-smtps"),
		dockertest.WithoutReuse(),
		dockertest.WithContainerConfig(func(cfg *container.Config) {
			cfg.ExposedPorts = network.PortSet{smtpPort: {}}
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// Fail the test if Docker does not confirm that the container is removed.
		if err := resource.Close(context.WithoutCancel(t.Context())); err != nil {
			t.Errorf("removing mailslurper container: %v", err)
		}
	})

	dep := &mailslurpDeployment{
		container: resource,
	}

	err = pool.Retry(t.Context(), 0, func() error {
		time.Sleep(1 * time.Second)

		conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%s", dep.SMTPPort()))
		if err != nil {
			return err
		}
		return conn.Close()
	})
	if err != nil {
		t.Fatal(err)
	}

	return dep
}
