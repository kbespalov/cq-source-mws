package cdn

import (
	"context"
	"time"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/cloudquery/plugin-sdk/v4/schema"
	cdnclient "go.mws.cloud/go-sdk/service/cdn/client"
	cdnsdk "go.mws.cloud/go-sdk/service/cdn/sdk"

	"cq-source-mws/client"
)

type egressIPRow struct {
	IPPrefix  string
	IPVersion string
	UpdatedAt time.Time
}

// EgressIPs is the global list of IPv4 and IPv6 CIDR prefixes used by CDN edge
// servers. The endpoint takes no project and returns the whole list at once.
func EgressIPs() *schema.Table {
	return &schema.Table{
		Name:        "mws_cdn_egress_ips",
		Description: "Global IPv4 and IPv6 egress CIDR prefixes of CDN servers",
		Resolver:    fetchEgressIPs,
		Multiplex:   client.GlobalMultiplex(),
		Columns: []schema.Column{
			{
				Name:       "ip_prefix",
				Type:       arrow.BinaryTypes.String,
				Resolver:   schema.PathResolver("IPPrefix"),
				PrimaryKey: true,
				NotNull:    true,
			},
			{
				Name:     "ip_version",
				Type:     arrow.BinaryTypes.String,
				Resolver: schema.PathResolver("IPVersion"),
			},
			{
				Name:     "updated_at",
				Type:     arrow.FixedWidthTypes.Timestamp_us,
				Resolver: schema.PathResolver("UpdatedAt"),
			},
		},
	}
}

func fetchEgressIPs(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	egress, err := cdnsdk.NewEgressIp(ctx, c.SDK)
	if err != nil {
		return err
	}

	return client.Fetch(func() ([]egressIPRow, error) {
		resp, err := egress.GetEgressIps(ctx, cdnclient.GetEgressIpsRequest{})
		if err != nil {
			return nil, err
		}
		v4 := resp.GetIpv4Prefixes()
		v6 := resp.GetIpv6Prefixes()
		updatedAt := resp.GetUpdatedAt()
		rows := make([]egressIPRow, 0, len(v4)+len(v6))
		for _, p := range v4 {
			rows = append(rows, egressIPRow{IPPrefix: p.GetIpPrefix(), IPVersion: "ipv4", UpdatedAt: updatedAt})
		}
		for _, p := range v6 {
			rows = append(rows, egressIPRow{IPPrefix: p.GetIpPrefix(), IPVersion: "ipv6", UpdatedAt: updatedAt})
		}
		return rows, nil
	}, res, nil)
}
