package harness

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

// RunTest executes a full end-to-end test for a given agent.
func RunTest(agentImage string, agentPort string, testPayload string) error {
	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return fmt.Errorf("could not create docker client: %w", err)
	}

	// 1. Create and Start the Container
	resp, err := cli.ContainerCreate(ctx, &container.Config{
		Image: agentImage,
	}, &container.HostConfig{
		PortBindings: nat.PortMap{
			nat.Port(agentPort + "/tcp"): []nat.PortBinding{
				{
					HostIP:   "0.0.0.0",
					HostPort: agentPort,
				},
			},
		},
	}, nil, nil, "")
	if err != nil {
		return fmt.Errorf("could not create container: %w", err)
	}

	if err := cli.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		return fmt.Errorf("could not start container: %w", err)
	}
	defer func() {
		fmt.Println("Stopping and removing container...")
		cli.ContainerStop(ctx, resp.ID, nil)
		cli.ContainerRemove(ctx, resp.ID, types.ContainerRemoveOptions{})
	}()

	fmt.Printf("Container %s started\n", resp.ID)
	// Give the container a moment to initialize
	time.Sleep(5 * time.Second)

	// 2. Trigger the Agent (example with HTTP POST)
	httpResp, err := http.Post(fmt.Sprintf("http://localhost:%s/trigger", agentPort), "application/json",
		strings.NewReader(testPayload))
	if err != nil {
		return fmt.Errorf("failed to make http call to agent: %w", err)
	}
	defer httpResp.Body.Close()

	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// 3. Assert the result
	fmt.Printf("Received response: %s\n", string(body))
	if httpResp.StatusCode != http.StatusOK {
		return fmt.Errorf("test failed: expected status 200, got %d", httpResp.StatusCode)
	}

	fmt.Println("Test Passed!")
	return nil
}
