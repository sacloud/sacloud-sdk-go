// Copyright 2026- The sacloud/sacloud-sdk-go Authors
// SPDX-License-Identifier: Apache-2.0

package networkingsuiteseg_test

import (
	"context"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	nws "github.com/sacloud/sacloud-sdk-go/api/networking-suite"
	seg "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg"
	v1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite-seg/apis/v1"
	nwsv1 "github.com/sacloud/sacloud-sdk-go/api/networking-suite/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/packages/testutil"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	"github.com/sacloud/sacloud-sdk-go/srn"
	"github.com/stretchr/testify/require"
)

func TestGatewayAPI(t *testing.T) {
	client := IntegratedClient(t)
	network, err := nws.NewClient(&theClient)
	require.NoError(t, err)

	ctx := t.Context()
	cfg, err := theClient.EndpointConfig()
	require.NoError(t, err)

	zone := getZone(t, cfg.Endpoints["networking_suite_seg"], cfg.Zone, seg.DefaultZone)
	networkZone := getZone(t, cfg.Endpoints["networking_suite"], cfg.Zone, nws.DefaultZone)
	require.Equal(t, zone, networkZone, "SEG and Networking Suite must use the same zone")

	routes := seg.NewServiceRouteOp(client)
	profiles := serviceAccessProfiles(t, routes, zone)
	region := profiles[0].Region
	name := testutil.RandomName("seg-", 8, testutil.CharSetAlphaNum)

	groups := nws.NewSubnetGroupsOp(network)
	group, err := groups.Create(ctx, nwsv1.CreateSubnetGroup{
		Name: name, IPv4AddressRangeCIDR: "192.168.10.0/24",
		Region: nwsv1.Region{Code: region.Code},
	})
	require.NoError(t, err)

	groupSRN := srn.MustParse(group.SRN)
	testutil.Cleanup(t, func(c context.Context) {
		require.NoError(t, groups.Delete(c, groupSRN))
	})

	gateways := seg.NewGatewayOp(client)
	gateway, err := gateways.Create(ctx, v1.CreateGateway{
		Name: name, Region: region, SubnetGroup: v1.SakuraResourceNameRef{Srn: group.SRN},
		GatewayClassName: profiles[0].GatewayClassName,
	})
	require.NoError(t, err)

	gatewaySRN := srn.MustParse(gateway.Srn)
	testutil.Cleanup(t, func(c context.Context) {
		require.NoError(t, gateways.Delete(c, gatewaySRN))
	})
	require.Equal(t, name, gateway.Name)
	require.Equal(t, group.SRN, gateway.SubnetGroup.Srn)

	params := v1.ListGatewaysParams{Limit: v1.NewOptInt32(100)}
	for {
		page, err := gateways.List(ctx, params)
		require.NoError(t, err)
		if slices.ContainsFunc(page.Items, func(item v1.ReadGateway) bool { return item.Srn == gateway.Srn }) {
			break
		}
		require.NotEmpty(t, page.NextCursor.Value, "gateway %s not found", gateway.Srn)
		params.Cursor = page.NextCursor
	}

	gatewayCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	for {
		current, err := gateways.Read(gatewayCtx, gatewaySRN)
		require.NoError(t, err)
		if current.Status == v1.GatewayStatusGATEWAYSTATUSCREATED {
			break
		}
		require.Equal(t, v1.GatewayStatusGATEWAYSTATUSCREATING, current.Status, "gateway %s", gatewaySRN)
		waitForNextRead(t, gatewayCtx, gatewaySRN)
	}

	updated, err := gateways.Update(ctx, gatewaySRN, v1.UpdateGateway{Name: name + "-updated"})
	require.NoError(t, err)
	require.Equal(t, name+"-updated", updated.Name)

	current, err := gateways.Read(ctx, gatewaySRN)
	require.NoError(t, err)
	require.Equal(t, updated.Name, current.Name)

	t.Run("ServiceRoute", func(t *testing.T) {
		ctx := t.Context()
		rule := v1.ServiceRouteRule{Backend: v1.ServiceRouteBackend{
			ServiceAccessProfile: v1.SakuraResourceNameRef{Srn: profiles[0].Srn},
		}}
		route, err := routes.Create(ctx, v1.CreateServiceRoute{
			Name: name, Gateway: v1.SakuraResourceNameRef{Srn: gateway.Srn}, Region: region, Rule: rule,
		})
		require.NoError(t, err)

		routeSRN := srn.MustParse(route.Srn)
		testutil.Cleanup(t, func(c context.Context) {
			require.NoError(t, routes.Delete(c, routeSRN))
		})
		require.Equal(t, name, route.Name)
		require.Equal(t, rule, route.Rule)

		list, err := routes.List(ctx, v1.ListServiceRoutesParams{GatewaySrn: v1.NewOptString(gateway.Srn)})
		require.NoError(t, err)
		require.Len(t, list.Items, 1)
		require.Equal(t, route.Srn, list.Items[0].Srn)

		current, err := routes.Read(ctx, routeSRN)
		require.NoError(t, err)
		require.Equal(t, rule, current.Rule)
		require.Equal(t, gateway.Srn, current.Gateway.Srn)

		ok := t.Run("SubnetAssociation", func(t *testing.T) {
			ctx := t.Context()
			subnets := nws.NewSubnetsOp(network)
			subnet, err := subnets.Create(ctx, nwsv1.CreateSubnet{
				Name: name, IPv4AddressRangeCIDR: "192.168.10.0/28",
				SubnetGroup: nwsv1.SakuraResourceNameRef{SRN: group.SRN}, Zone: nwsv1.Zone{Code: zone},
			})
			require.NoError(t, err)

			subnetSRN := srn.MustParse(subnet.SRN)
			testutil.Cleanup(t, func(c context.Context) {
				require.NoError(t, subnets.Delete(c, subnetSRN))
			})

			addresses := nws.NewAddressesOp(network)
			address, err := addresses.Create(ctx, nws.AddressCreateParams{SubnetSRN: subnetSRN})
			require.NoError(t, err)

			addressSRN := srn.MustParse(address.SRN)
			testutil.Cleanup(t, func(c context.Context) {
				require.NoError(t, addresses.Delete(c, addressSRN))
			})

			associations := seg.NewSubnetAssociationOp(client)
			association, err := associations.Create(ctx, v1.CreateSubnetAssociation{
				Name: name, Gateway: v1.SakuraResourceNameRef{Srn: gateway.Srn}, Zone: v1.ZoneRef{Code: zone},
				Subnet: v1.SakuraResourceNameRef{Srn: subnet.SRN}, Address: v1.SakuraResourceNameRef{Srn: address.SRN},
			})
			require.NoError(t, err)

			associationSRN := srn.MustParse(association.Srn)
			t.Logf("subnet association=%s status=%s", associationSRN, association.Status)
			testutil.Cleanup(t, func(c context.Context) {
				require.NoError(t, associations.Delete(c, associationSRN))
				deleteCtx, cancel := context.WithTimeout(c, 5*time.Minute)
				defer cancel()
				for {
					_, err := associations.Read(deleteCtx, associationSRN)
					if saclient.IsNotFoundError(err) {
						return
					}
					require.NoError(t, err)
					waitForNextRead(t, deleteCtx, associationSRN)
				}
			}, 5*time.Minute)
			require.NotEqual(t, v1.SubnetAssociationStatusSUBNETASSOCIATIONSTATUSFAILED, association.Status)
			require.Equal(t, name, association.Name)

			list, err := associations.List(ctx, v1.ListSubnetAssociationsParams{GatewaySrn: v1.NewOptString(gateway.Srn)})
			require.NoError(t, err)
			require.Len(t, list.Items, 1)
			require.Equal(t, association.Srn, list.Items[0].Srn)

			createCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
			defer cancel()

			for {
				current, err := associations.Read(createCtx, associationSRN)
				require.NoError(t, err)

				switch current.Status {
				case v1.SubnetAssociationStatusSUBNETASSOCIATIONSTATUSCREATING:
					waitForNextRead(t, createCtx, associationSRN)
				case v1.SubnetAssociationStatusSUBNETASSOCIATIONSTATUSCREATED:
					require.Equal(t, gateway.Srn, current.Gateway.Srn)
					require.Equal(t, subnet.SRN, current.Subnet.Srn)
					require.Equal(t, address.SRN, current.Address.Srn)
					if len(current.ActiveServiceRoutes) == 0 {
						waitForNextRead(t, createCtx, associationSRN)
						continue
					}
					require.Len(t, current.ActiveServiceRoutes, 1)
					require.Equal(t, route.Srn, current.ActiveServiceRoutes[0].Srn)
					return
				default:
					t.Fatalf("subnet association %s: status=%s gateway=%s subnet=%s address=%s profile=%s",
						associationSRN, current.Status, current.Gateway.Srn, current.Subnet.Srn, current.Address.Srn, profiles[0].Srn)
				}
			}
		})
		if !ok {
			return
		}

		if len(profiles) > 1 {
			rule.Backend.ServiceAccessProfile.Srn = profiles[1].Srn
		}
		updated, err := routes.Update(ctx, routeSRN, v1.UpdateServiceRoute{Rule: rule})
		require.NoError(t, err)
		require.Equal(t, rule, updated.Rule)

		current, err = routes.Read(ctx, routeSRN)
		require.NoError(t, err)
		require.Equal(t, rule, current.Rule)
	})
}

func waitForNextRead(t *testing.T, ctx context.Context, resource srn.SRN) {
	t.Helper()
	select {
	case <-ctx.Done():
		t.Fatalf("waiting for %s: %v", resource, ctx.Err())
	case <-time.After(2 * time.Second):
	}
}

func getZone(t *testing.T, urlStr, zone, defaultZone string) string {
	t.Helper()

	if urlStr == "" {
		if zone == "" {
			return defaultZone
		}
		return strings.Trim(zone, "/")
	} else {
		u, err := url.ParseRequestURI(urlStr)
		if err != nil {
			t.Fatalf("failed to parse URL: %v", err)
		}
		parts := strings.Split(u.Path, "/")
		if len(parts) < 4 {
			t.Fatalf("unexpected URL path format: %s", u.Path)
		}
		return parts[3]
	}
}

func serviceAccessProfiles(t *testing.T, routes seg.ServiceRouteAPI, zone string) []v1.ReadServiceAccessProfile {
	t.Helper()

	var profiles []v1.ReadServiceAccessProfile
	params := v1.ListServiceAccessProfilesParams{Limit: v1.NewOptInt32(100)}
	for {
		page, err := routes.ListServiceAccessProfiles(t.Context(), params)
		require.NoError(t, err)

		for _, profile := range page.Items {
			if profile.GatewayClassName == v1.GatewayClassGATEWAYCLASSSEGPRIVATEACCESSP2P && slices.Contains(profile.AvailableZoneCodes, zone) {
				profiles = append(profiles, profile)
			}
		}
		if len(profiles) >= 2 || page.NextCursor.Value == "" {
			break
		}
		params.Cursor = page.NextCursor
	}
	require.NotEmpty(t, profiles, "no service access profile available in %s", zone)

	return profiles
}
