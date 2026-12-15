// Copyright 2026- The sacloud/apprun-dedicated-api-go authors
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/google/uuid"
	apprun_dedicated "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated"
	application "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/application"
	"github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/autoscalinggroup"
	cluster "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/cluster"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/workernode"
	super "github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/require"
)

var theClient saclient.Client

type encodable interface {
	Encode(*jx.Encoder)
}

func mocker(v encodable, s int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s)

		if s == http.StatusNoContent {
			return
		}

		if v == nil {
			return
		}

		e := new(jx.Encoder)
		v.Encode(e)
		_, _ = w.Write(e.Bytes())
	}
}

func NewTestClient(t *testing.T, v encodable, s ...int) (c *v1.Client, e error) {
	s = append(s, http.StatusOK)
	h := mocker(v, s[0])
	sv := httptest.NewServer(h)
	t.Cleanup(sv.Close)

	sa, e := theClient.DupWith(saclient.WithTestServer(sv))
	require.NoError(t, e)

	c, e = apprun_dedicated.NewClientWithAPIRootURL(sa, sv.URL)
	require.NoError(t, e)

	require.NoError(t, sa.Populate())

	return
}

func IntegratedApplication(ctx context.Context, assert *require.Assertions, client *v1.Client, cid v1.ClusterID) (aid v1.ApplicationID, deleter func(context.Context)) {
	api := application.NewApplicationOp(client)
	assert.NotNil(api)

	appName := super.RandomName("test-", 15, super.CharSetAlphaNum)
	app, err := api.Create(ctx, appName, cid)
	assert.NoError(err)
	assert.NotNil(app)

	aid = app.ApplicationID
	deleter = func(c context.Context) {
		err := api.Delete(c, aid)
		assert.NoError(err)
	}

	return
}

func IntegratedClient(
	t *testing.T,
) (
	assert *require.Assertions,
	client *v1.Client,
) {
	super.PreCheckTestAcc(t)
	super.PreCheckEnvsFunc("SAKURA_APPRUN_DEDICATED_SERVICE_PRINCIPAL_ID")(t)

	assert = require.New(t)
	err := theClient.SetEnviron(os.Environ())
	assert.NoError(err)

	err = theClient.Populate()
	assert.NoError(err)

	authen, err := theClient.DupWith(saclient.WithTraceMode("error"))
	assert.NoError(err)

	err = authen.Populate()
	assert.NoError(err)

	client, err = apprun_dedicated.NewClient(authen)
	assert.NoError(err)

	return
}

func FakeCN() string {
	h := super.RandomName("host", 32, super.CharSetAlphaNum)
	return fmt.Sprintf("%s.xn--eckwd4c7cu47r2wf.jp", h)
}

func FakeCertificate() (ret v1.ReadCertificate) {
	ret.SetFake()
	ret.SetSubjectAlternativeNames(make([]string, 3))
	for i := range ret.SubjectAlternativeNames {
		ret.SubjectAlternativeNames[i] = FakeCN()
	}
	ret.SetNotBeforeSec(FakeTime())
	ret.SetNotAfterSec(FakeTime())
	ret.SetCreated(FakeTime())
	ret.SetUpdated(FakeTime())
	return
}

func Fake400Error() (ret v1.Error) {
	ret.SetFake()
	ret.SetStatus(http.StatusBadRequest)
	return
}

func Fake403Error() (ret v1.Error) {
	ret.SetFake()
	ret.SetStatus(http.StatusForbidden)
	return
}

func Fake404Error() (ret v1.Error) {
	ret.SetFake()
	ret.SetStatus(http.StatusNotFound)
	return
}

//nolint:nakedret
func OreSign() (certPEM, keyPEM []byte, err error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)

	if err != nil {
		return
	}

	key, err := x509.MarshalECPrivateKey(priv)

	if err != nil {
		return
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))

	if err != nil {
		return
	}

	tpl := x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName: FakeCN(),
		},
		NotBefore: time.Now().Add(-time.Hour),
		NotAfter:  time.Now().Add(365 * 24 * time.Hour),

		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	der, err := x509.CreateCertificate(rand.Reader, &tpl, &tpl, &priv.PublicKey, priv)

	if err != nil {
		return
	}

	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: key})
	return
}

func FakeApplicationVersion() (ret v1.ReadApplicationVersion) {
	ret.SetFake()
	ret.SetVersion(1)
	ret.SetCPU(128)
	ret.SetMemory(128)
	ret.FixedScale.Reset()
	ret.MinScale.Reset()
	ret.MaxScale.Reset()
	ret.ScaleInThreshold.Reset()
	ret.ScaleOutThreshold.Reset()
	return
}

func FakeAutoScalingGroupNodeInterface() (ret v1.AutoScalingGroupNodeInterface) {
	ret.SetInterfaceIndex(0)
	ret.SetUpstream("shared")
	ret.SetIpPool(make([]v1.IpRange, 0))
	ret.NetmaskLen.SetTo(24)
	ret.DefaultGateway.SetTo("192.168.1.1")
	ret.PacketFilterID.SetTo("filter-id")
	ret.SetConnectsToLB(true)
	return
}

func FakeAutoScalingGroup() (ret v1.ReadAutoScalingGroup) {
	ret.SetAutoScalingGroupID(v1.AutoScalingGroupID(uuid.New()))
	ret.SetName("test-asg")
	ret.SetZone("is1a")
	ret.SetNameServers([]v1.Ipv4{"133.242.0.3"})
	ret.SetWorkerServiceClassPath("/is1a/server/1/core-2-2")
	ret.SetMinNodes(1)
	ret.SetMaxNodes(3)
	ret.SetWorkerNodeCount(2)
	ret.SetDeleting(false)
	ret.SetInterfaces([]v1.AutoScalingGroupNodeInterface{FakeAutoScalingGroupNodeInterface()})
	return
}

func FakeApplication() (ret v1.ReadApplication) {
	ret.SetApplicationID(v1.ApplicationID(uuid.New()))
	ret.SetName("test-app")
	ret.SetClusterID(v1.ClusterID(uuid.New()))
	ret.SetClusterName("test-cluster")
	ret.ActiveVersion.SetToNull()
	ret.DesiredCount.SetToNull()
	ret.SetScalingCooldownSeconds(300)
	return
}

func FakeLoadBalancerInterface() (ret v1.LoadBalancerInterface) {
	ret.SetInterfaceIndex(0)
	ret.SetUpstream("shared")
	ret.SetIpPool(make([]v1.IpRange, 0))
	ret.NetmaskLen.SetTo(24)
	ret.DefaultGateway.SetTo("192.168.1.1")
	ret.Vip.SetTo("203.0.113.1")
	ret.VirtualRouterID.SetTo(1)
	ret.PacketFilterID.SetTo("filter-id")
	return
}

func FakeLoadBalancer() (ret v1.ReadLoadBalancerSummary) {
	ret.SetLoadBalancerID(v1.LoadBalancerID(uuid.New()))
	ret.SetName("test-lb")
	ret.SetServiceClassPath("/is1a/load-balancer/1/core-2-2")
	ret.SetNameServers([]v1.Ipv4{"133.242.0.3"})
	ret.SetCreated(FakeTime())
	ret.SetDeleting(false)
	return
}

// FakeTime returns a fake timestamp with second granularity.
// Time fields in the API are encoded as UNIX seconds, so sub-second
// precision does not survive a JSON round trip; fakes compared after
// encoding/decoding must use this.
func FakeTime() time.Time {
	return time.Unix(1234567890, 0)
}

func FakeLoadBalancerDetail() (ret v1.ReadLoadBalancer) {
	ret.SetLoadBalancerID(v1.LoadBalancerID(uuid.New()))
	ret.SetName("test-lb")
	ret.SetServiceClassPath("/is1a/load-balancer/1/core-2-2")
	ret.SetNameServers([]v1.Ipv4{"133.242.0.3"})
	ret.SetInterfaces([]v1.LoadBalancerInterface{FakeLoadBalancerInterface()})
	ret.SetCreated(FakeTime())
	ret.SetDeleting(false)
	return
}

func FakeLoadBalancerNodeInterfaceAddress() (ret v1.LoadBalancerNodeInterfaceAddress) {
	ret.SetAddress("192.168.1.100")
	ret.SetVip(true)
	return
}

func FakeLoadBalancerNodeInterface() (ret v1.LoadBalancerNodeInterface) {
	ret.SetInterfaceIndex(0)
	ret.SetAddresses([]v1.LoadBalancerNodeInterfaceAddress{FakeLoadBalancerNodeInterfaceAddress()})
	return
}

func FakeLoadBalancerNode() (ret v1.LoadBalancerNode) {
	ret.SetLoadBalancerNodeID(v1.LoadBalancerNodeID(uuid.New()))
	var nilString v1.NilString
	nilString.SetToNull()
	ret.SetResourceID(nilString)
	ret.SetInterfaces([]v1.LoadBalancerNodeInterface{FakeLoadBalancerNodeInterface()})
	ret.SetStatus(v1.LoadBalancerNodeStatusHealthy)
	ret.ArchiveVersion.SetTo("1.0.0")
	ret.CreateErrorMessage.Reset()
	ret.SetCreated(FakeTime())
	return
}

func FakeLoadBalancerNodeSummary() (ret v1.LoadBalancerNode) {
	ret.SetLoadBalancerNodeID(v1.LoadBalancerNodeID(uuid.New()))
	var nilString v1.NilString
	nilString.SetToNull()
	ret.SetResourceID(nilString)
	ret.SetInterfaces([]v1.LoadBalancerNodeInterface{FakeLoadBalancerNodeInterface()})
	ret.SetStatus(v1.LoadBalancerNodeStatusHealthy)
	ret.ArchiveVersion.SetTo("1.0.0")
	ret.CreateErrorMessage.Reset()
	ret.SetCreated(FakeTime())
	return
}

func RepeatedList[T, U any](yield func(*U) ([]T, *U)) (ret []T) {
	var cursor *U
	for {
		var items []T
		items, cursor = yield(cursor)
		ret = append(ret, items...)
		if cursor == nil {
			break
		}
	}
	return
}

func IntegratedCluster(ctx context.Context, assert *require.Assertions, client *v1.Client) (cid v1.ClusterID, deleter func(context.Context)) {
	api := cluster.NewClusterOp(client)
	assert.NotNil(api)

	spid := os.Getenv("SAKURA_APPRUN_DEDICATED_SERVICE_PRINCIPAL_ID")
	clusterName := super.RandomName("test-", 15, super.CharSetAlphaNum)
	cluster, err := api.Create(ctx, cluster.CreateParams{
		Name:               clusterName,
		ServicePrincipalID: spid,
		LetsEncryptEmail:   nil,
		Ports: []v1.ClusterLoadBalancerPort{
			{
				Port:     443,
				Protocol: v1.ClusterLoadBalancerPortProtocolHTTPS,
			},
		},
	})
	assert.NoError(err)
	assert.NotNil(cluster)

	cid = cluster.ClusterID
	deleter = func(c context.Context) {
		err := api.Delete(c, cid)
		assert.NoError(err)
	}

	return
}

func IntegratedAsg(ctx context.Context, assert *require.Assertions, client *v1.Client, cid v1.ClusterID) (asgID v1.AutoScalingGroupID, deleter func(context.Context)) {
	api := autoscalinggroup.NewAutoScalingGroupOp(client, cid)
	assert.NotNil(api)

	asgName := super.RandomName("test-", 15, super.CharSetAlphaNum)
	asg, err := api.Create(ctx, autoscalinggroup.CreateParams{
		Name:                   asgName,
		Zone:                   "is1a",
		NameServers:            []v1.Ipv4{"133.242.0.3"},
		WorkerServiceClassPath: "cloud/apprun/dedicated/worker/1vcpu_2gb", // :FIXME: there is no way to find a minimal class
		MinNodes:               1,
		MaxNodes:               1,
		Interfaces: []autoscalinggroup.NodeInterface{{
			InterfaceIndex: 0,
			Upstream:       "shared",
			IpPool:         []v1.IpRange{},
			NetmaskLen:     nil,
			DefaultGateway: nil,
			PacketFilterID: nil,
			ConnectsToLB:   true,
		}},
	})
	assert.NoError(err)
	assert.NotNil(asg)

	asgID = asg.AutoScalingGroupID
	deleter = func(c context.Context) {
		// worker node deletion may take some time
		nodeop := workernode.NewWorkerNodeOp(client, cid, asgID)
		tkr := time.NewTicker(16 * time.Second)
		defer tkr.Stop()

		nodes := RepeatedList(func(cursor *v1.WorkerNodeID) (res []v1.WorkerNodeSummary, next *v1.WorkerNodeID) {
			res, next, err := nodeop.List(c, 10, cursor)
			assert.NoError(err)
			return
		})
		if len(nodes) != 0 {
			for _, node := range nodes {
				err := nodeop.Update(c, node.WorkerNodeID, true)
				assert.NoError(err)
				fmt.Printf("requested: to drain %v\n", uuid.UUID(node.WorkerNodeID).String())
			}
		loop1:
			for {
				var alive []workernode.WorkerNodeDetail
				for _, node := range nodes {
					node, err := nodeop.Read(c, node.WorkerNodeID)
					if saclient.IsNotFoundError(err) {
						// gone, nothing to do
						continue
					} else if node.Creating {
						fmt.Printf("waiting for WN creation: %v\n", uuid.UUID(node.WorkerNodeID).String())
						alive = append(alive, *node)
					}
				}
				if len(alive) == 0 {
					break loop1
				} else {
					select {
					case <-c.Done():
						assert.Fail("timeout while waiting for worker nodes to be drained")
						break loop1
					case <-tkr.C:
						continue loop1
					}
				}
			}
		}
		err := api.Delete(c, asgID)
		assert.NoError(err)

	loop2:
		for {
			select {
			case <-c.Done():
				assert.Fail("timeout while waiting for worker nodes to be drained")
				break loop2
			case <-tkr.C:
				actual, err := api.Read(c, asgID)

				switch {
				case saclient.IsNotFoundError(err):
					break loop2
				case err != nil:
					assert.NoError(err)
				default:
					assert.NotNil(actual)
					fmt.Printf("waiting for ASG deletion: %v\n", uuid.UUID(actual.AutoScalingGroupID).String())
				}
			}
		}
	}

	return
}
