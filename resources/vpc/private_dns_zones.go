package vpc

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	vpcclient "go.mws.cloud/go-sdk/service/vpc/client"
	vpcmodel "go.mws.cloud/go-sdk/service/vpc/model"
	vpcsdk "go.mws.cloud/go-sdk/service/vpc/sdk"

	"cq-source-mws/client"
)

// privateDnsZoneColumn joins a DNS record back to its private DNS zone.
const privateDnsZoneColumn = "private_dns_zone_id"

func PrivateDnsZones() *schema.Table {
	return &schema.Table{
		Name:        "mws_vpc_private_dns_zones",
		Description: "Private DNS zones of every network",
		Resolver:    fetchPrivateDnsZones,
		Transform:   client.TransformResource(&vpcmodel.PrivateDnsZoneOptionalResponse{}),
		Columns:     client.ChildColumns(networkColumn),
		Relations: []*schema.Table{
			PrivateDnsRecords(),
		},
	}
}

func fetchPrivateDnsZones(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	network, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	zones, err := vpcsdk.NewPrivateDnsZone(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := vpcclient.ListPrivateDnsZonesRequest{Project: c.ProjectName, Network: network}
	return client.List(ctx, req, zones.ListPrivateDnsZones, res, c.Skip(serviceName))
}
