package mmysql

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	mmysqlclient "go.mws.cloud/go-sdk/service/mmysql/client"
	mmysqlmodel "go.mws.cloud/go-sdk/service/mmysql/model"
	mmysqlsdk "go.mws.cloud/go-sdk/service/mmysql/sdk"

	"cq-source-mws/client"
)

func Backups() *schema.Table {
	return &schema.Table{
		Name:        "mws_mmysql_backups",
		Description: "Backups of every managed MySQL cluster",
		Resolver:    fetchBackups,
		Transform:   client.TransformResource(&mmysqlmodel.BackupOptionalResponse{}),
		Columns:     client.ChildColumns(clusterColumn),
	}
}

func fetchBackups(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	cluster, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	backups, err := mmysqlsdk.NewBackup(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := mmysqlclient.ListBackupRequest{Project: c.ProjectName, Cluster: cluster}
	return client.List(ctx, req, backups.ListBackup, res, c.Skip(serviceName))
}
