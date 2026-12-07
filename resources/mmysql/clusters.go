// Package mmysql holds the tables of the managed MySQL service: the clusters
// of a project, and what lives inside each of them.
package mmysql

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	mmysqlclient "go.mws.cloud/go-sdk/service/mmysql/client"
	mmysqlmodel "go.mws.cloud/go-sdk/service/mmysql/model"
	mmysqlsdk "go.mws.cloud/go-sdk/service/mmysql/sdk"

	"cq-source-mws/client"
)

const (
	// serviceName is what a skipped project is logged under.
	serviceName = "mmysql"
	// clusterColumn joins a nested table back to its cluster.
	clusterColumn = "cluster_id"
)

func Clusters() *schema.Table {
	return &schema.Table{
		Name:        "mws_mmysql_clusters",
		Description: "Managed MySQL clusters of every synced project",
		Resolver:    fetchClusters,
		Multiplex:   client.ProjectMultiplex(),
		Transform:   client.TransformResource(&mmysqlmodel.MysqlClusterOptionalResponse{}),
		Columns:     client.ProjectHierarchyColumns(),
		Relations: []*schema.Table{
			ClusterUsers(),
			ClusterDatabases(),
			ClusterRoleBindings(),
			Backups(),
		},
	}
}

func fetchClusters(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	clusters, err := mmysqlsdk.NewMysqlCluster(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := mmysqlclient.ListMysqlClustersRequest{Project: c.ProjectName}
	return client.List(ctx, req, clusters.ListMysqlClusters, res, c.Skip(serviceName))
}
