/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Command credential-provider-aws serves EKS credentials to cluster-gateway.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/oam-dev/cluster-gateway/credential-providers/sdk"
	"github.com/spf13/pflag"
	"k8s.io/utils/clock"

	"github.com/kubevela/aws-auth-provider/internal/provider"
)

func main() {
	p, o, err := build(os.Args[1:], os.Getenv)
	if errors.Is(err, pflag.ErrHelp) {
		fmt.Print(err)
		return
	}
	if err != nil {
		slog.Error("credential-provider-aws cannot start", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err = sdk.Run(ctx, p, o)
	stop()
	if err != nil {
		slog.Error("credential-provider-aws stopped", "error", err)
		os.Exit(1)
	}
}

// build parses the flags, loads the settings and the identities, and returns what main passes to sdk.Run.
func build(args []string, getenv func(string) string) (sdk.Provider, sdk.Options, error) {
	o := sdk.Options{Name: "aws"}
	var (
		configFile     string
		advertisePodIP bool
	)
	fs := pflag.NewFlagSet("credential-provider-aws", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&configFile, "config-file", "", "path of the settings file (allowedRoles, defaultIdentity)")
	fs.BoolVar(&advertisePodIP, "advertise-pod-ip", false, "advertise the pod IP from env POD_IP and the port of --listen-address, so cluster-gateway dials the leader pod itself; not with --advertise-address")
	sdk.BindFlags(fs, &o)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil, sdk.Options{}, usage(fs.FlagUsages())
		}
		return nil, sdk.Options{}, err
	}
	if fs.NArg() > 0 {
		return nil, sdk.Options{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if configFile == "" {
		return nil, sdk.Options{}, errors.New("--config-file is required")
	}
	if advertisePodIP {
		addr, err := podAddress(o, getenv)
		if err != nil {
			return nil, sdk.Options{}, err
		}
		o.AdvertiseAddress = addr
	}
	settings, err := provider.LoadSettings(configFile)
	if err != nil {
		return nil, sdk.Options{}, err
	}
	identities, err := provider.Identities(getenv)
	if err != nil {
		return nil, sdk.Options{}, err
	}
	names := provider.IdentityNames(identities)
	if _, ok := identities[settings.DefaultIdentity]; !ok {
		return nil, sdk.Options{}, fmt.Errorf("defaultIdentity %s is not available in this pod (available: %s)", settings.DefaultIdentity, strings.Join(names, ","))
	}
	o.ExtraRegistrationData = map[string]string{"identities": strings.Join(names, ",")}
	return provider.New(settings, identities, provider.NewClients(), clock.RealClock{}), o, nil
}

// podAddress returns the pod IP joined with the port of the gRPC listen address (default 8443).
// The leader writes it to the registration Secret, so only the leader receives calls, and the
// self-signed serving certificate is issued for that IP.
func podAddress(o sdk.Options, getenv func(string) string) (string, error) {
	if o.AdvertiseAddress != "" {
		return "", errors.New("--advertise-pod-ip and --advertise-address cannot be set together")
	}
	ip := net.ParseIP(getenv("POD_IP"))
	if ip == nil {
		return "", fmt.Errorf("--advertise-pod-ip needs env POD_IP to hold an IP address, got %q", getenv("POD_IP"))
	}
	port := "8443"
	if o.ListenAddress != "" {
		_, p, err := net.SplitHostPort(o.ListenAddress)
		if err != nil || p == "" {
			return "", fmt.Errorf("--listen-address %q must be host:port or :port", o.ListenAddress)
		}
		port = p
	}
	return net.JoinHostPort(ip.String(), port), nil
}

// usage is the error build returns for --help: its text is the flag usage only, and it is pflag.ErrHelp.
type usage string

func (u usage) Error() string      { return string(u) }
func (usage) Is(target error) bool { return target == pflag.ErrHelp }
