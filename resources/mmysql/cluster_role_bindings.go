package mmysql

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	mmysqlclient "go.mws.cloud/go-sdk/service/mmysql/client"
	mmysqlmodel "go.mws.cloud/go-sdk/service/mmysql/model"
	mmysqlsdk "go.mws.cloud/go-sdk/service/mmysql/sdk"

	"cq-source-mws/client"
)

func ClusterRoleBindings() *schema.Table {
	return &schema.Table{
		Name:        "mws_mmysql_cluster_role_bindings",
		Description: "Who holds which role on every managed MySQL cluster",
		Resolver:    fetchClusterRoleBindings,
		Transform:   client.TransformResource(&mmysqlmodel.RoleBindingOptionalResponse{}),
		Columns:     client.ChildColumns(clusterColumn),
	}
}

func fetchClusterRoleBindings(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	cluster, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	bindings, err := mmysqlsdk.NewMysqlRoleBinding(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := mmysqlclient.ListRoleBindingsRequest{Project: c.ProjectName, Cluster: cluster}
	return client.List(ctx, req, bindings.ListRoleBindings, res, c.Skip(serviceName))
}
