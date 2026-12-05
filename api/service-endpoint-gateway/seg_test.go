// Copyright 2026- The sacloud/service-endpoint-gateway-api-go Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package seg_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/go-faster/jx"
	seg "github.com/sacloud/sacloud-sdk-go/api/service-endpoint-gateway"
	v1 "github.com/sacloud/sacloud-sdk-go/api/service-endpoint-gateway/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServiceEndpointGatewayOp(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := seg.NewServiceEndpointGatewayOp(c)
	require.NotNil(t, op)
}

func TestNewServiceEndpointGatewayOpWithPowerRetryConfig(t *testing.T) {
	c := MockedClient(t, nil, http.StatusOK)
	op := seg.NewServiceEndpointGatewayOpWithPowerRetryConfig(c, seg.PowerRetryConfig{
		Interval: time.Millisecond,
		Timeout:  time.Second,
	})
	require.NotNil(t, op)
}

var fakeBadRequest = map[string]any{
	"is_fatal":   true,
	"status":     "400 Bad Request",
	"error_code": "bad_request",
	"error_msg":  "bad request",
}

func segOp(t *testing.T, v any, s ...int) seg.ServiceEndpointGatewayAPI {
	// take an addressable pointer so that ogen-generated types can be
	// encoded via their pointer-receiver Encode method
	if v == nil {
		// maybe we want to panic here?
		return seg.NewServiceEndpointGatewayOp(MockedClient(t, nil, s...))
	}
	rv := reflect.New(reflect.TypeOf(v))
	rv.Elem().Set(reflect.ValueOf(v))
	return seg.NewServiceEndpointGatewayOp(MockedClient(t, rv.Interface(), s...))
}

func TestOp_List(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ModelsApplianceListServiceEndpointGatewaysResponseBody
		expected.SetFake()
		var appliance v1.ModelsApplianceAppliance
		appliance.SetFake()
		appliance.SetInterfaces(make([]v1.ModelsNetworkInterface, 0))
		appliance.SetTags(make([]jx.Raw, 0))
		expected.SetAppliances([]v1.ModelsApplianceAppliance{appliance})

		res, err := segOp(t, expected).List(t.Context())

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Len(t, res.Appliances, 1)
		assert.Equal(t, &expected, res)
	})

	t.Run("400", func(t *testing.T) {
		_, err := segOp(t, fakeBadRequest, http.StatusBadRequest).List(t.Context())

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestOp_Create(t *testing.T) {
	request := v1.ModelsApplianceCreateServiceEndpointGatewayRequest{
		Appliance: v1.ModelsApplianceApplianceCreateBody{
			Remark: v1.ModelsRemarkApplianceCreateRemark{
				Switch: v1.ModelsRemarkSwitchRemark{
					ID: "112700051234",
				},
				Network: v1.ModelsRemarkNetworkRemark{
					NetworkMaskLen: 24,
				},
				Servers: []v1.ModelsRemarkServerRemark{
					{
						IPAddress: "192.168.0.11",
					},
				},
			},
		},
	}

	t.Run("202", func(t *testing.T) {
		var appliance v1.ModelsApplianceAppliance
		appliance.SetFake()
		appliance.SetInterfaces(make([]v1.ModelsNetworkInterface, 0))
		appliance.SetTags(make([]jx.Raw, 0))
		var expected v1.ModelsApplianceCreateServiceEndpointGatewayResponseBody
		expected.SetFake()
		expected.SetAppliance(appliance)

		actual, err := segOp(t, expected, http.StatusAccepted).Create(t.Context(), request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := segOp(t, fakeBadRequest, http.StatusBadRequest).Create(t.Context(), request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestOp_Read(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var appliance v1.ModelsApplianceAppliance
		appliance.SetFake()
		appliance.SetInterfaces(make([]v1.ModelsNetworkInterface, 0))
		appliance.SetTags(make([]jx.Raw, 0))
		var expected v1.ModelsApplianceReadServiceEndpointGatewayResponseBody
		expected.SetFake()
		expected.SetAppliance(appliance)

		actual, err := segOp(t, expected).Read(t.Context(), "112700051234")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := segOp(t, fakeBadRequest, http.StatusBadRequest).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})

	t.Run("404", func(t *testing.T) {
		_, err := segOp(t, fakeBadRequest, http.StatusNotFound).Read(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, saclient.StatusCodeOf(err))
		require.True(t, saclient.IsNotFoundError(err))
		assert.ErrorContains(t, err, "API Error 404")
	})
}

func TestOp_Update(t *testing.T) {
	request := v1.ModelsApplianceUpdateServiceEndpointGatewayRequest{
		Appliance: v1.ModelsApplianceApplianceUpdateBody{
			Settings: v1.ModelsSettingsApplianceSettings{
				ServiceEndpointGateway: v1.ModelsSettingsServiceEndpointGatewaySettings{
					EnabledServices: []v1.ModelsSettingsEnabledService{
						{
							Type: v1.ModelsSettingsEnabledServiceTypeObjectStorage,
							Config: v1.ModelsSettingsServiceConfig{
								Endpoints: []string{
									"s3.isk01.sakurastorage.jp",
								},
							},
						},
					},
				},
			},
		},
	}

	t.Run("200", func(t *testing.T) {
		var appliance v1.ModelsApplianceAppliance
		appliance.SetFake()
		appliance.SetInterfaces(make([]v1.ModelsNetworkInterface, 0))
		appliance.SetTags(make([]jx.Raw, 0))

		var expected v1.ModelsApplianceReadServiceEndpointGatewayResponseBody
		expected.SetFake()
		expected.SetAppliance(appliance)

		actual, err := segOp(t, expected).Update(t.Context(), "112700051234", request)

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := segOp(t, fakeBadRequest, http.StatusBadRequest).Update(t.Context(), "", request)

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestOp_Apply(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ModelsApplianceApplianceApplyResponseBody
		expected.SetFake()

		err := segOp(t, expected).Apply(t.Context(), "112700051234")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := segOp(t, fakeBadRequest, http.StatusBadRequest).Apply(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestOp_Delete(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ModelsApplianceReadServiceEndpointGatewayResponseBody
		expected.SetFake()

		err := segOp(t, expected).Delete(t.Context(), "112700051234")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := segOp(t, fakeBadRequest, http.StatusBadRequest).Delete(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestOp_ReadInterface(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ModelsApplianceReadServiceEndpointGatewayInterfaceResponseBody
		expected.SetFake()

		actual, err := segOp(t, expected).ReadInterface(t.Context(), "112700051234", "1")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := segOp(t, fakeBadRequest, http.StatusBadRequest).ReadInterface(t.Context(), "", "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestOp_ReadPowerStatus(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ModelsPowerReadServiceEndpointGatewayPowerStatusResponseBody
		expected.SetFake()

		actual, err := segOp(t, expected).ReadPowerStatus(t.Context(), "112700051234")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := segOp(t, fakeBadRequest, http.StatusBadRequest).ReadPowerStatus(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestOp_PowerOn(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ModelsPowerUpdateServiceEndpointGatewayPowerStatusResponseBody
		expected.SetFake()

		actual, err := segOp(t, expected).PowerOn(t.Context(), "112700051234")

		require.NoError(t, err)
		require.NotNil(t, actual)
		assert.Equal(t, &expected, actual)
	})

	t.Run("400", func(t *testing.T) {
		_, err := segOp(t, fakeBadRequest, http.StatusBadRequest).PowerOn(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestOp_Shutdown(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ModelsPowerUpdateServiceEndpointGatewayPowerStatusResponseBody
		expected.SetFake()

		err := segOp(t, expected).Shutdown(t.Context(), "112700051234")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := segOp(t, fakeBadRequest, http.StatusBadRequest).Shutdown(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func TestOp_Reset(t *testing.T) {
	t.Run("200", func(t *testing.T) {
		var expected v1.ModelsPowerUpdateServiceEndpointGatewayPowerStatusResponseBody
		expected.SetFake()

		err := segOp(t, expected).Reset(t.Context(), "112700051234")

		require.NoError(t, err)
	})

	t.Run("400", func(t *testing.T) {
		err := segOp(t, fakeBadRequest, http.StatusBadRequest).Reset(t.Context(), "")

		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, saclient.StatusCodeOf(err))
		assert.ErrorContains(t, err, "API Error 400")
	})
}

func segAPISetup(t *testing.T) (ctx context.Context, api seg.ServiceEndpointGatewayAPI) {
	ctx = t.Context()
	api = seg.NewServiceEndpointGatewayOp(IntegratedClient(t))

	return
}

func TestOpFULL(t *testing.T) {
	ctx, segAPI := segAPISetup(t)

	t.Run("smoke", func(t *testing.T) {
		// prepare for create (by iaas API)
		switchID := os.Getenv("SAKURA_SEG_SWITCH_ID")
		serverIPAddress := os.Getenv("SAKURA_SEG_SERVER_IP")

		// netmask length for construct instance, should be between 1 and 32
		networkMaskLen, err := strconv.ParseInt(os.Getenv("SAKURA_SEG_NETMASK_LEN"), 10, 32)
		int32NetworkMaskLen := int32(networkMaskLen)
		if err != nil {
			t.Fatalf("invalid SAKURA_SEG_NETMASK_LEN(valid:1-32): %v", err)
		}

		// create seg instance id for control and cleanup in defer
		id := ""

		result := t.Run("Create", func(t *testing.T) {
			request := v1.ModelsApplianceCreateServiceEndpointGatewayRequest{
				Appliance: v1.ModelsApplianceApplianceCreateBody{
					Remark: v1.ModelsRemarkApplianceCreateRemark{
						Switch: v1.ModelsRemarkSwitchRemark{
							ID: switchID,
						},
						Network: v1.ModelsRemarkNetworkRemark{
							NetworkMaskLen: int32NetworkMaskLen,
						},
						Servers: []v1.ModelsRemarkServerRemark{
							{
								IPAddress: serverIPAddress,
							},
						},
					},
				},
			}
			resp, err := segAPI.Create(ctx, request)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp == nil {
				t.Fatal("expected response but got nil")
			}
			id = resp.Appliance.ID

			err = waitForInstanceStatus(t, ctx, segAPI, id, v1.ModelsInstanceInstanceStatusUp)
			if err != nil {
				t.Fatalf("instance did not become up in time: %v", err)
			}
		})

		testutil.Cleanup(t, func(ctx context.Context) {
			if id != "" {
				err := deleteAppliance(t, ctx, segAPI, id)
				if err != nil {
					t.Fatalf("unexpected error on delete: %v", err)
				}
				t.Log("Defer PowerOp.Delete succeeded")
			}
		})

		if !result {
			t.Fatal("skipping rest of tests due to Create failure")
		}

		t.Run("List", func(t *testing.T) {
			resp, err := segAPI.List(ctx)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp == nil {
				t.Fatal("expected response but got nil")
			}
			if len(resp.Appliances) == 0 {
				t.Fatal("expected at least one appliance but got zero")
			}
			if !assert.Contains(t, func() []string {
				respIds := make([]string, len(resp.Appliances))
				for i, appliance := range resp.Appliances {
					respIds[i] = appliance.ID
				}
				return respIds
			}(), id) {
				t.Fatalf("expected to find created appliance ID %s in list response", id)
			}
		})
		t.Run("Read", func(t *testing.T) {
			resp, err := segAPI.Read(ctx, id)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp == nil {
				t.Fatal("expected response but got nil")
			}
			assert.Equal(t, id, resp.Appliance.ID)
		})
		t.Run("ReadInterface", func(t *testing.T) {
			interfaceID := "1"
			resp, err := segAPI.ReadInterface(ctx, id, interfaceID)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp == nil {
				t.Fatal("expected response but got nil")
			}
		})

		t.Run("Update and Apply", func(t *testing.T) {
			crEndpoints := os.Getenv("SAKURA_SEG_CR_ENDPOINTS")
			monitorEndpoint := os.Getenv("SAKURA_SEG_MONITORING_ENDPOINTS")
			dnsPrivateZone := os.Getenv("SAKURA_SEG_DNS_PRIVATEZONE")
			dnsUpstreamServer1 := os.Getenv("SAKURA_SEG_DNS_UPSTREAM_SERVER_1")
			dnsUpstreamServer2 := os.Getenv("SAKURA_SEG_DNS_UPSTREAM_SERVER_2")
			settings := v1.ModelsSettingsApplianceSettings{
				ServiceEndpointGateway: v1.ModelsSettingsServiceEndpointGatewaySettings{
					EnabledServices: []v1.ModelsSettingsEnabledService{
						{
							Type: v1.ModelsSettingsEnabledServiceTypeObjectStorage,
							Config: v1.ModelsSettingsServiceConfig{
								Endpoints: []string{
									"s3.isk01.sakurastorage.jp",
									"s3.tky01.sakurastorage.jp",
									"s3.arc02.sakurastorage.jp",
								},
							},
						},
						{
							Type: v1.ModelsSettingsEnabledServiceTypeMonitoringSuite,
							Config: v1.ModelsSettingsServiceConfig{
								Endpoints: []string{
									monitorEndpoint,
								},
							},
						},
						{
							Type: v1.ModelsSettingsEnabledServiceTypeContainerRegistry,
							Config: v1.ModelsSettingsServiceConfig{
								Endpoints: []string{
									crEndpoints,
								},
							},
						},
						{
							Type: v1.ModelsSettingsEnabledServiceTypeAppRunDedicatedControlPlane,
							Config: v1.ModelsSettingsServiceConfig{
								Mode: v1.OptModelsSettingsServiceConfigMode{
									Value: v1.ModelsSettingsServiceConfigModeManaged,
									Set:   true,
								},
							},
						},
						{
							Type: v1.ModelsSettingsEnabledServiceTypeAIEngine,
							Config: v1.ModelsSettingsServiceConfig{
								Endpoints: []string{
									"api.ai.sakura.ad.jp",
								},
							},
						},
						{
							Type: v1.ModelsSettingsEnabledServiceTypeSimpleAI,
							Config: v1.ModelsSettingsServiceConfig{
								Endpoints: []string{
									"simpleai.is1.api.sacloud.jp",
								},
							},
						},
					},
					MonitoringSuite: v1.OptModelsSettingsMonitoringSuiteSettings{
						Value: v1.ModelsSettingsMonitoringSuiteSettings{
							Enabled: v1.ModelsSettingsMonitoringSuiteSettingsEnabledTrue,
						},
						Set: true,
					},
					DNSForwarding: v1.OptModelsSettingsDNSForwardingSettings{
						Value: v1.ModelsSettingsDNSForwardingSettings{
							Enabled:           v1.ModelsSettingsDNSForwardingSettingsEnabledTrue,
							PrivateHostedZone: v1.NewOptString(dnsPrivateZone),
							UpstreamDNS1:      v1.NewOptString(dnsUpstreamServer1),
							UpstreamDNS2:      v1.NewOptString(dnsUpstreamServer2),
						},
						Set: true,
					},
				},
			}

			request := v1.ModelsApplianceUpdateServiceEndpointGatewayRequest{
				Appliance: v1.ModelsApplianceApplianceUpdateBody{
					Settings: settings,
				},
			}
			resp, err := segAPI.Update(ctx, id, request)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp == nil {
				t.Fatal("expected response but got nil")
			}

			err = segAPI.Apply(ctx, id)
			if err != nil {
				t.Fatalf("unexpected error on apply: %v", err)
			}
			res, err := segAPI.Read(ctx, id)
			if err != nil {
				t.Fatalf("unexpected error on read: %v", err)
			}
			if res == nil {
				t.Fatal("expected response but got nil")
			}
			assert.Equal(t, settings.ServiceEndpointGateway.EnabledServices, res.Appliance.Settings.Value.ServiceEndpointGateway.EnabledServices)
		})
		t.Run("Shutdown and PowerOn", func(t *testing.T) {
			err := segAPI.Shutdown(ctx, id)
			if err != nil {
				t.Fatalf("unexpected error on shutdown: %v", err)
			}
			err = waitForInstanceStatus(t, ctx, segAPI, id, v1.ModelsInstanceInstanceStatusDown)
			if err != nil {
				t.Fatalf("instance did not become down in time: %v", err)
			}
			_, err = segAPI.PowerOn(ctx, id)
			if err != nil {
				t.Fatalf("unexpected error on power on: %v", err)
			}
			err = waitForInstanceStatus(t, ctx, segAPI, id, v1.ModelsInstanceInstanceStatusUp)
			if err != nil {
				t.Fatalf("instance did not become up in time: %v", err)
			}
		})

		t.Run("Reset", func(t *testing.T) {
			err := segAPI.Reset(ctx, id)
			if err != nil {
				t.Fatalf("unexpected error on reset: %v", err)
			}
		})

		t.Run("GetPowerStatus", func(t *testing.T) {
			resp, err := segAPI.ReadPowerStatus(ctx, id)
			if err != nil {
				t.Fatalf("unexpected error on get power status: %v", err)
			}
			if resp == nil {
				t.Fatal("expected response but got nil")
			}
			assert.Equal(t, v1.ModelsInstanceInstanceForPowerStatusUp, resp.Instance.Status)
		})

		t.Run("Delete", func(t *testing.T) {
			err := deleteAppliance(t, ctx, segAPI, id)
			if err != nil {
				t.Fatalf("unexpected error on delete: %v", err)
			}
			id = "" // prevent double delete in defer
		})
	})
}

func deleteAppliance(t *testing.T, ctx context.Context, api seg.ServiceEndpointGatewayAPI, id string) error {
	needShutdown, err := checkInstanceStatus(t, ctx, api, id, v1.ModelsInstanceInstanceStatusUp)
	if err != nil {
		t.Logf("Failed to check instance status before delete, attempting shutdown just in case: %v", err)
		return err
	}
	if needShutdown {
		err := api.Shutdown(ctx, id)
		if err != nil {
			t.Logf("Failed to shutdown instance before delete: %v", err)
			return err
		}
		err = waitForInstanceStatus(t, ctx, api, id, v1.ModelsInstanceInstanceStatusDown)
		if err != nil {
			t.Logf("Instance did not become down in time before delete: %v", err)
			return err
		}
	}
	return api.Delete(ctx, id)
}

func waitForInstanceStatus(t *testing.T, ctx context.Context, api seg.ServiceEndpointGatewayAPI, id string, status v1.ModelsInstanceInstanceStatus) error {
	withTimeout, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		ok, err := checkInstanceStatus(t, ctx, api, id, status)
		if err != nil {
			return err
		}
		if ok {
			return nil // desired status reached
		}
		select {
		case <-withTimeout.Done():
			return errors.New("timeout waiting for condition")
		case <-ticker.C:
			// retry
		}
	}
}

func checkInstanceStatus(t *testing.T, ctx context.Context, api seg.ServiceEndpointGatewayAPI, id string,
	requestStatus v1.ModelsInstanceInstanceStatus) (bool, error) {
	resp, err := api.Read(ctx, id)
	if err != nil {
		t.Errorf("failed to read instance status: %v", err)
		return false, err
	}
	if resp == nil {
		return false, nil
	}
	currentStatus, set := resp.Appliance.Instance.Status.Get()
	if !set {
		return false, nil
	}
	return currentStatus == requestStatus, nil
}
