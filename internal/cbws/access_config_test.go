// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

package cbws

import (
	"context"
	"net"
	"regexp"
	"strings"
	"testing"

	computepb "go.cbws.cloud/api/compute/v1alpha1"
	"go.cbws.cloud/sdk/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/marlinc/packer-plugin-cbws/version"
)

func TestUserAgent(t *testing.T) {
	want := "packer-plugin-cbws/" + version.PluginVersion.FormattedVersion()
	if got := UserAgent(); got != want {
		t.Fatalf("UserAgent() = %q, want %q", got, want)
	}
	if !regexp.MustCompile(`^packer-plugin-cbws/\d+\.\d+\.\d+`).MatchString(UserAgent()) {
		t.Fatalf("UserAgent() = %q is not <name>/<semver>", UserAgent())
	}
}

// Checks the User-Agent header the server actually receives.
func TestComputeClientSendsUserAgent(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	got := make(chan string, 1)
	srv := grpc.NewServer(grpc.UnknownServiceHandler(func(_ interface{}, stream grpc.ServerStream) error {
		md, _ := metadata.FromIncomingContext(stream.Context())
		got <- strings.Join(md.Get("user-agent"), ",")

		return status.Error(1, "test server")
	}))
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	extraClientOptions = []option.ClientOption{
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
	}
	t.Cleanup(func() { extraClientOptions = nil })

	c := &AccessConfig{Project: "test", ComputeEndpoint: lis.Addr().String()}
	client, err := c.ComputeClient(context.Background())
	if err != nil {
		t.Fatalf("ComputeClient: %v", err)
	}

	_, _ = client.UnderlyingClient().GetImage(context.Background(), &computepb.GetImageRequest{Name: "projects/p/images/i"})

	ua := <-got
	if !strings.HasPrefix(ua, UserAgent()+" ") {
		t.Fatalf("user-agent = %q, want it to start with %q", ua, UserAgent())
	}
	if !strings.Contains(ua, "go-cbws/") {
		t.Errorf("user-agent = %q, want the SDK token go-cbws/<version> after the plugin token", ua)
	}
	t.Logf("user-agent on the wire: %s", ua)
}
