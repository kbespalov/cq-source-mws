// Package mvalkey holds the tables of the managed Valkey service: the clusters
// of a project and the users of each cluster.
package mvalkey

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	mvalkeyclient "go.mws.cloud/go-sdk/service/mvalkey/client"
	mvalkeymodel "go.mws.cloud/go-sdk/service/mvalkey/model"
	mvalkeysdk "go.mws.cloud/go-sdk/service/mvalkey/sdk"

	"cq-source-mws/client"
)

const (
	// serviceName is what a skipped project is logged under.
	serviceName = "mvalkey"
	// clusterColumn joins a nested table back to its cluster.
	clusterColumn = "cluster_id"
)

func Clusters() *schema.Table {
	return &schema.Table{
		Name:        "mws_mvalkey_clusters",
		Description: "Managed Valkey clusters of every synced project",
		Resolver:    fetchClusters,
		Multiplex:   client.ProjectMultiplex(),
		Transform:   client.TransformResource(&mvalkeymodel.ValkeyClusterOptionalResponse{}),
		Columns:     client.ProjectHierarchyColumns(),
		Relations: []*schema.Table{
			Users(),
		},
	}
}

func fetchClusters(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	clusters, err := mvalkeysdk.NewValkey(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := mvalkeyclient.ListValkeyClustersRequest{Project: c.ProjectName}
	return client.List(ctx, req, clusters.ListValkeyClusters, res, c.Skip(serviceName))
}
