package mkafka

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	mkafkaclient "go.mws.cloud/go-sdk/service/mkafka/client"
	mkafkamodel "go.mws.cloud/go-sdk/service/mkafka/model"
	mkafkasdk "go.mws.cloud/go-sdk/service/mkafka/sdk"

	"cq-source-mws/client"
)

func ClusterRoleBindings() *schema.Table {
	return &schema.Table{
		Name:        "mws_mkafka_cluster_role_bindings",
		Description: "Who holds which role on every managed Kafka cluster",
		Resolver:    fetchClusterRoleBindings,
		Transform:   client.TransformResource(&mkafkamodel.KafkaRoleBindingOptionalResponse{}),
		Columns:     client.ChildColumns(clusterColumn),
	}
}

func fetchClusterRoleBindings(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	cluster, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	bindings, err := mkafkasdk.NewKafkaRoleBinding(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := mkafkaclient.ListKafkaRoleBindingsRequest{Project: c.ProjectName, Cluster: cluster}
	return client.List(ctx, req, bindings.ListKafkaRoleBindings, res, c.Skip(serviceName))
}
