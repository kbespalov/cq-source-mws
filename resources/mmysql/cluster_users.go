package mmysql

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	mmysqlclient "go.mws.cloud/go-sdk/service/mmysql/client"
	mmysqlmodel "go.mws.cloud/go-sdk/service/mmysql/model"
	mmysqlsdk "go.mws.cloud/go-sdk/service/mmysql/sdk"

	"cq-source-mws/client"
)

func ClusterUsers() *schema.Table {
	return &schema.Table{
		Name:        "mws_mmysql_cluster_users",
		Description: "Users of every managed MySQL cluster",
		Resolver:    fetchClusterUsers,
		Transform:   client.TransformResource(&mmysqlmodel.MysqlClusterUserOptionalResponse{}),
		Columns:     client.ChildColumns(clusterColumn),
	}
}

func fetchClusterUsers(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	cluster, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	users, err := mmysqlsdk.NewMysqlClusterUser(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := mmysqlclient.ListClusterUsersRequest{Project: c.ProjectName, Cluster: cluster}
	return client.List(ctx, req, users.ListClusterUsers, res, c.Skip(serviceName))
}
