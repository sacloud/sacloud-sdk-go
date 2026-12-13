// Copyright 2026- The sacloud/apprun-dedicated-api-go authors
// SPDX-License-Identifier: Apache-2.0

package loadbalancer

import (
	"context"
	"time"

	v1 "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/common"
	"github.com/sacloud/sacloud-sdk-go/common/packages/into"
)

type LoadBalancerAPI interface {
	// List returns the list of LoadBalancers, paginated.
	// Pass nil to `cursor` to get the first page, or
	// previously returned `nextCursor` to get the next page.
	List(ctx context.Context, maxItems int64, cursor *v1.LoadBalancerID) (list []v1.ReadLoadBalancerSummary, nextCursor *v1.LoadBalancerID, err error)
	Create(ctx context.Context, params CreateParams) (lb *v1.LoadBalancerIdentifier, err error)
	Read(ctx context.Context, id v1.LoadBalancerID) (lb *LoadBalancerDetail, err error)
	Delete(ctx context.Context, id v1.LoadBalancerID) error

	// ListNodes returns the list of LoadBalancerNodes, paginated.
	// Pass nil to `cursor` to get the first page.
	ListNodes(ctx context.Context, lbID v1.LoadBalancerID, maxItems int64, cursor *v1.LoadBalancerNodeID) (list []v1.LoadBalancerNode, nextCursor *v1.LoadBalancerNodeID, err error)
	ReadNode(ctx context.Context, lbID v1.LoadBalancerID, nodeID v1.LoadBalancerNodeID) (node *LoadBalancerNodeDetail, err error)
}

type LoadBalancerOp struct {
	client             *v1.Client
	clusterID          v1.ClusterID
	autoScalingGroupID v1.AutoScalingGroupID
}

func NewLoadBalancerOp(client *v1.Client, clusterID v1.ClusterID, autoScalingGroupID v1.AutoScalingGroupID) *LoadBalancerOp {
	return &LoadBalancerOp{
		client:             client,
		clusterID:          clusterID,
		autoScalingGroupID: autoScalingGroupID,
	}
}

func (op *LoadBalancerOp) List(ctx context.Context, maxItems int64, cursor *v1.LoadBalancerID) (list []v1.ReadLoadBalancerSummary, nextCursor *v1.LoadBalancerID, err error) {
	res, err := common.ErrorFromDecodedResponse("LoadBalancer.List", func() (*v1.ListLoadBalancersResponse, error) {
		return op.client.ListLoadBalancers(ctx, v1.ListLoadBalancersParams{
			ClusterID:          op.clusterID,
			AutoScalingGroupID: op.autoScalingGroupID,
			Cursor:             into.Opt[v1.OptLoadBalancerID](cursor),
			MaxItems:           maxItems,
		})
	})

	if res != nil {
		list = res.LoadBalancers
		nextCursor = common.FromOpt(res.NextCursor)
	}

	return
}

func (op *LoadBalancerOp) Create(ctx context.Context, params CreateParams) (lb *v1.LoadBalancerIdentifier, err error) {
	res, err := common.ErrorFromDecodedResponse("LoadBalancer.Create", func() (*v1.CreateLoadBalancerResponse, error) {
		return op.client.CreateLoadBalancer(ctx, new(params.into()), v1.CreateLoadBalancerParams{
			ClusterID:          op.clusterID,
			AutoScalingGroupID: op.autoScalingGroupID,
		})
	})

	if res != nil {
		lb = &res.LoadBalancer
	}

	return
}

func (op *LoadBalancerOp) Read(ctx context.Context, id v1.LoadBalancerID) (lb *LoadBalancerDetail, err error) {
	res, err := common.ErrorFromDecodedResponse("LoadBalancer.Read", func() (*v1.ReadLoadBalancerResponse, error) {
		return op.client.ReadLoadBalancer(ctx, v1.ReadLoadBalancerParams{
			ClusterID:          op.clusterID,
			AutoScalingGroupID: op.autoScalingGroupID,
			LoadBalancerID:     id,
		})
	})

	if res != nil {
		var detail LoadBalancerDetail
		detail.from(&res.LoadBalancer)
		lb = &detail
	}

	return
}

func (op *LoadBalancerOp) Delete(ctx context.Context, id v1.LoadBalancerID) error {
	return common.ErrorFromDecodedResponseE("LoadBalancer.Delete", func() error {
		return op.client.DeleteLoadBalancer(ctx, v1.DeleteLoadBalancerParams{
			ClusterID:          op.clusterID,
			AutoScalingGroupID: op.autoScalingGroupID,
			LoadBalancerID:     id,
		})
	})
}

func (op *LoadBalancerOp) ListNodes(ctx context.Context, lbID v1.LoadBalancerID, maxItems int64, cursor *v1.LoadBalancerNodeID) (list []v1.LoadBalancerNode, nextCursor *v1.LoadBalancerNodeID, err error) {
	res, err := common.ErrorFromDecodedResponse("LoadBalancer.ListNode", func() (*v1.ListLoadBalancerNodesResponse, error) {
		return op.client.ListLoadBalancerNodes(ctx, v1.ListLoadBalancerNodesParams{
			ClusterID:          op.clusterID,
			AutoScalingGroupID: op.autoScalingGroupID,
			LoadBalancerID:     lbID,
			Cursor:             into.Opt[v1.OptLoadBalancerNodeID](cursor),
			MaxItems:           maxItems,
		})
	})

	if res != nil {
		list = res.LoadBalancerNodes
		nextCursor = common.FromOpt(res.NextCursor)
	}

	return
}

func (op *LoadBalancerOp) ReadNode(ctx context.Context, lbID v1.LoadBalancerID, nodeID v1.LoadBalancerNodeID) (node *LoadBalancerNodeDetail, err error) {
	res, err := common.ErrorFromDecodedResponse("LoadBalancer.ReadNode", func() (*v1.ReadLoadBalancerNodeResponse, error) {
		return op.client.ReadLoadBalancerNode(ctx, v1.ReadLoadBalancerNodeParams{
			ClusterID:          op.clusterID,
			AutoScalingGroupID: op.autoScalingGroupID,
			LoadBalancerID:     lbID,
			LoadBalancerNodeID: nodeID,
		})
	})

	if res != nil {
		var detail LoadBalancerNodeDetail
		detail.from(&res.LoadBalancerNode)
		node = &detail
	}

	return
}

var _ LoadBalancerAPI = (*LoadBalancerOp)(nil)

type LoadBalancerInterface struct {
	InterfaceIndex  int16        `json:"interfaceIndex"`
	Upstream        string       `json:"upstream"`
	IpPool          []v1.IpRange `json:"ipPool"`
	NetmaskLen      *int16       `json:"netmaskLen"`
	DefaultGateway  *string      `json:"defaultGateway"`
	Vip             *string      `json:"vip"`
	VirtualRouterID *int16       `json:"virtualRouterID"`
	PacketFilterID  *string      `json:"packetFilterID"`
}

func (l LoadBalancerInterface) into() (ret v1.LoadBalancerInterface) {
	ret.SetInterfaceIndex(l.InterfaceIndex)
	ret.SetUpstream(l.Upstream)
	ret.SetIpPool(l.IpPool)
	ret.SetNetmaskLen(into.Opt[v1.OptInt16](l.NetmaskLen))
	ret.SetDefaultGateway(into.Opt[v1.OptString](l.DefaultGateway))
	ret.SetVip(into.Opt[v1.OptString](l.Vip))
	ret.SetVirtualRouterID(into.Opt[v1.OptInt16](l.VirtualRouterID))
	ret.SetPacketFilterID(into.Opt[v1.OptString](l.PacketFilterID))

	return
}

func (l *LoadBalancerInterface) From(res *v1.LoadBalancerInterface) {
	l.InterfaceIndex = res.GetInterfaceIndex()
	l.Upstream = res.GetUpstream()
	l.IpPool = res.GetIpPool()
	l.NetmaskLen = common.FromOpt(res.GetNetmaskLen())
	l.DefaultGateway = common.FromOpt(res.GetDefaultGateway())
	l.Vip = common.FromOpt(res.GetVip())
	l.VirtualRouterID = common.FromOpt(res.GetVirtualRouterID())
	l.PacketFilterID = common.FromOpt(res.GetPacketFilterID())
}

type NodeInterface struct {
	InterfaceIndex int16                  `json:"interfaceIndex"`
	Addresses      []NodeInterfaceAddress `json:"addresses"`
}

func (n *NodeInterface) From(res *v1.LoadBalancerNodeInterface) {
	n.InterfaceIndex = res.GetInterfaceIndex()
	n.Addresses = common.MapSlice(res.GetAddresses(), common.ConvertFrom[v1.LoadBalancerNodeInterfaceAddress, NodeInterfaceAddress]())
}

type NodeInterfaceAddress struct {
	Address string `json:"address"`
	Vip     bool   `json:"vip"`
}

func (n *NodeInterfaceAddress) From(res *v1.LoadBalancerNodeInterfaceAddress) {
	n.Address = res.GetAddress()
	n.Vip = res.GetVip()
}

type CreateParams struct {
	Name             string                  `json:"name"`
	ServiceClassPath string                  `json:"serviceClassPath"`
	NameServers      []v1.Ipv4               `json:"nameServers"`
	Interfaces       []LoadBalancerInterface `json:"interfaces"`
}

func (c CreateParams) into() (ret v1.CreateLoadBalancerRequest) {
	ret.SetName(c.Name)
	ret.SetServiceClassPath(c.ServiceClassPath)
	ret.SetNameServers(c.NameServers)
	ret.SetInterfaces(common.MapSlice(c.Interfaces, LoadBalancerInterface.into))

	return
}

type LoadBalancerDetail struct {
	LoadBalancerID   v1.LoadBalancerID       `json:"loadBalancerID"`
	Name             string                  `json:"name"`
	ServiceClassPath string                  `json:"serviceClassPath"`
	NameServers      []v1.Ipv4               `json:"nameServers"`
	Interfaces       []LoadBalancerInterface `json:"interfaces"`
	Created          time.Time               `json:"created"`
	Deleting         bool                    `json:"deleting"`
}

func (l *LoadBalancerDetail) from(res *v1.ReadLoadBalancer) {
	l.LoadBalancerID = res.GetLoadBalancerID()
	l.Name = res.GetName()
	l.ServiceClassPath = res.GetServiceClassPath()
	l.NameServers = res.GetNameServers()
	l.Interfaces = common.MapSlice(res.GetInterfaces(), common.ConvertFrom[v1.LoadBalancerInterface, LoadBalancerInterface]())
	l.Created = res.GetCreated()
	l.Deleting = res.GetDeleting()
}

type LoadBalancerNodeDetail struct {
	LoadBalancerNodeID v1.LoadBalancerNodeID     `json:"loadBalancerNodeID"`
	ResourceID         *string                   `json:"resourceID"`
	Interfaces         []NodeInterface           `json:"interfaces"`
	Status             v1.LoadBalancerNodeStatus `json:"status"`
	ArchiveVersion     *string                   `json:"archiveVersion"`
	CreateErrorMessage *string                   `json:"createErrorMessage"`
	Created            time.Time                 `json:"created"`
}

func (l *LoadBalancerNodeDetail) from(res *v1.LoadBalancerNode) {
	l.LoadBalancerNodeID = res.GetLoadBalancerNodeID()
	l.ResourceID = common.FromOpt(res.GetResourceID())
	l.Interfaces = common.MapSlice(res.GetInterfaces(), common.ConvertFrom[v1.LoadBalancerNodeInterface, NodeInterface]())
	l.Status = res.GetStatus()
	l.ArchiveVersion = common.FromOpt(res.GetArchiveVersion())
	l.CreateErrorMessage = common.FromOpt(res.GetCreateErrorMessage())
	l.Created = res.GetCreated()
}
