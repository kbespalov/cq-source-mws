package vpc

import (
	"context"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/cloudquery/plugin-sdk/v4/schema"
	vpcclient "go.mws.cloud/go-sdk/service/vpc/client"
	vpcmodel "go.mws.cloud/go-sdk/service/vpc/model"
	vpcsdk "go.mws.cloud/go-sdk/service/vpc/sdk"

	"cq-source-mws/client"
)

func PrivateDnsRecords() *schema.Table {
	return &schema.Table{
		Name:        "mws_vpc_private_dns_records",
		Description: "Private DNS records of every private DNS zone",
		Resolver:    fetchPrivateDnsRecords,
		Transform:   client.TransformResource(&vpcmodel.PrivateDnsRecordOptionalResponse{}),
		Columns: append(client.ChildColumns(privateDnsZoneColumn), schema.Column{
			Name:     networkColumn,
			Type:     arrow.BinaryTypes.String,
			Resolver: schema.ParentColumnResolver(networkColumn),
		}),
	}
}

func fetchPrivateDnsRecords(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	network, err := client.ParentColumnValue(parent, networkColumn)
	if err != nil {
		return err
	}
	zone, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	records, err := vpcsdk.NewPrivateDnsRecord(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := vpcclient.ListPrivateDnsRecordsRequest{
		Project:        c.ProjectName,
		Network:        network,
		PrivateDnsZone: zone,
	}
	return client.List(ctx, req, records.ListPrivateDnsRecords, res, c.Skip(serviceName))
}
