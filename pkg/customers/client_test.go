// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package customers

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/antihax/optional"
	"github.com/moov-io/base/docker"
	moovcustomers "github.com/moov-io/customers/pkg/client"

	"github.com/moov-io/paygate/pkg/config"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moov-io/base/log"
	"github.com/ory/dockertest/v4"
)

type customersDeployment struct {
	client     Client
	underlying *moovcustomers.APIClient
}

// runContainer starts a container and removes it when the test finishes. The
// test fails if Docker does not confirm that the container is removed.
func runContainer(t *testing.T, pool dockertest.Pool, repository string, opts ...dockertest.RunOption) dockertest.Resource {
	t.Helper()

	resource, err := pool.Run(t.Context(), repository, opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := resource.Close(context.WithoutCancel(t.Context())); err != nil {
			t.Errorf("removing %s container: %v", repository, err)
		}
	})
	return resource
}

// joinNetwork starts the container on the given network, so the container
// can reach other containers on that network from its first moment.
func joinNetwork(net dockertest.Network) dockertest.RunOption {
	return dockertest.WithHostConfig(func(cfg *container.HostConfig) {
		cfg.NetworkMode = container.NetworkMode(net.Inspect().Name)
	})
}

// exposePort publishes the given container port on the Docker host, even when
// the image does not declare it with EXPOSE.
func exposePort(port string) dockertest.RunOption {
	p := network.MustParsePort(port)
	return dockertest.WithContainerConfig(func(cfg *container.Config) {
		if cfg.ExposedPorts == nil {
			cfg.ExposedPorts = network.PortSet{}
		}
		cfg.ExposedPorts[p] = struct{}{}
	})
}

func spawnCustomers(t *testing.T) *customersDeployment {
	// no t.Helper() call so we know where it failed

	if testing.Short() {
		t.Skip("-short flag enabled")
	}
	if !docker.Enabled() {
		t.Skip("Docker not enabled")
	}

	// Spawn Customers docker image. The pool, containers and network are
	// removed when the test finishes.
	pool := dockertest.NewPoolT(t, "")

	testNetwork := pool.CreateNetworkT(t, fmt.Sprintf("paygate-customers-%d", time.Now().UnixNano()), nil)

	// moov/watchman:static ships frozen list data and listens on :8084.
	// Passing -http.addr=:8080 (the old v1 flag) is ignored by current images,
	// and 8080 is no longer EXPOSEd, so GetPort("8080/tcp") was empty.
	watchmanContainer := runContainer(t, pool, "moov/watchman",
		dockertest.WithTag("static"),
		dockertest.WithHostname("watchman"),
		dockertest.WithoutReuse(),
		joinNetwork(testNetwork),
		exposePort("8084/tcp"),
	)

	watchmanPort := watchmanContainer.GetPort("8084/tcp")
	if watchmanPort == "" {
		t.Fatal("watchman container did not publish 8084/tcp")
	}

	err := pool.Retry(t.Context(), 0, func() error {
		resp, err := http.DefaultClient.Get(fmt.Sprintf("http://127.0.0.1:%s/ping", watchmanPort))
		if err != nil {
			return err
		}
		return resp.Body.Close()
	})
	if err != nil {
		t.Fatal(err)
	}

	customersContainer := runContainer(t, pool, "moov/customers",
		dockertest.WithTag("v0.5.0-dev25"),
		dockertest.WithCmd([]string{"-http.addr=:8080"}),
		dockertest.WithEnv([]string{"WATCHMAN_ENDPOINT=http://watchman:8084"}),
		dockertest.WithoutReuse(),
		joinNetwork(testNetwork),
		exposePort("8080/tcp"),
	)

	customersPort := customersContainer.GetPort("8080/tcp")
	if customersPort == "" {
		t.Fatal("customers container did not publish 8080/tcp")
	}

	cfg := config.Customers{
		Debug:    testing.Verbose(),
		Endpoint: fmt.Sprintf("http://127.0.0.1:%s", customersPort),
	}
	client := NewClient(log.NewNopLogger(), cfg, nil)
	err = pool.Retry(t.Context(), 0, func() error {
		return client.Ping()
	})
	if err != nil {
		t.Fatal(err)
	}
	deployment := &customersDeployment{
		client: client,
	}
	if c, ok := client.(*moovClient); ok {
		deployment.underlying = c.underlying
	}
	return deployment
}

func TestCustomers__client(t *testing.T) {
	cfg := config.Customers{
		Endpoint: "",
	}
	if client := NewClient(log.NewNopLogger(), cfg, nil); client == nil {
		t.Fatal("expected non-nil client")
	}

	// Spawn an Customers Docker image and ping against it
	deployment := spawnCustomers(t)
	if err := deployment.client.Ping(); err != nil {
		t.Fatal(err)
	}
}

func TestCustomers(t *testing.T) {
	deployment := spawnCustomers(t)

	if err := deployment.client.Ping(); err != nil {
		t.Fatal(err)
	}

	cust := createCustomer(t, deployment)
	cust, err := deployment.client.Lookup("moov", cust.CustomerID, "requestID")
	if err != nil {
		t.Fatal(err)
	}
	if cust == nil || cust.CustomerID == "" {
		t.Fatal("nil Customer")
	}

}

func TestCustomers__OFACSearch(t *testing.T) {
	deployment := spawnCustomers(t)

	if err := deployment.client.Ping(); err != nil {
		t.Fatal(err)
	}

	cust := createCustomer(t, deployment)

	_, err := deployment.client.LatestOFACSearch("moov", cust.CustomerID, "requestID")
	if err != nil {
		t.Fatal(err)
	}

	result, err := deployment.client.RefreshOFACSearch("moov", cust.CustomerID, "requestID")
	if err != nil {
		t.Fatal(err)
	}
	if result.EntityId == "" || result.Match < 0.01 {
		t.Errorf("result=%#v", result)
	}
}

func createCustomer(t *testing.T, deployment *customersDeployment) *moovcustomers.Customer {
	req := moovcustomers.CreateCustomer{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane.doe@moov.io",
		Type:      moovcustomers.CUSTOMERTYPE_INDIVIDUAL,
	}
	opts := &moovcustomers.CreateCustomerOpts{
		XOrganization: optional.NewString("moov"),
	}
	cust, resp, err := deployment.underlying.CustomersApi.CreateCustomer(context.Background(), req, opts)
	if resp != nil {
		resp.Body.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	return &cust
}
