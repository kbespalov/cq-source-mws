package mmysql

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	mmysqlclient "go.mws.cloud/go-sdk/service/mmysql/client"
	mmysqlmodel "go.mws.cloud/go-sdk/service/mmysql/model"
	mmysqlsdk "go.mws.cloud/go-sdk/service/mmysql/sdk"

	"cq-source-mws/client"
)

func ClusterDatabases() *schema.Table {
	return &schema.Table{
		Name:        "mws_mmysql_cluster_databases",
		Description: "Databases of every managed MySQL cluster",
		Resolver:    fetchClusterDatabases,
		Transform:   client.TransformResource(&mmysqlmodel.MysqlClusterDatabaseOptionalResponse{}),
		Columns:     client.ChildColumns(clusterColumn),
	}
}

func fetchClusterDatabases(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	cluster, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	databases, err := mmysqlsdk.NewMysqlClusterDatabase(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := mmysqlclient.ListDatabasesRequest{Project: c.ProjectName, Cluster: cluster}
	return client.List(ctx, req, databases.ListDatabases, res, c.Skip(serviceName))
}
