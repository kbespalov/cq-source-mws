package mvalkey

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	mvalkeyclient "go.mws.cloud/go-sdk/service/mvalkey/client"
	mvalkeymodel "go.mws.cloud/go-sdk/service/mvalkey/model"
	mvalkeysdk "go.mws.cloud/go-sdk/service/mvalkey/sdk"

	"cq-source-mws/client"
)

func Users() *schema.Table {
	return &schema.Table{
		Name:        "mws_mvalkey_users",
		Description: "Users of every managed Valkey cluster",
		Resolver:    fetchUsers,
		Transform:   client.TransformResource(&mvalkeymodel.ValkeyUserOptionalResponse{}),
		Columns:     client.ChildColumns(clusterColumn),
	}
}

func fetchUsers(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	cluster, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	users, err := mvalkeysdk.NewValkeyUser(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := mvalkeyclient.ListValkeyUsersRequest{Project: c.ProjectName, Cluster: cluster}
	return client.List(ctx, req, users.ListValkeyUsers, res, c.Skip(serviceName))
}
