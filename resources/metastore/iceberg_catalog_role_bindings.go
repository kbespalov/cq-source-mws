package metastore

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	commonmodel "go.mws.cloud/go-sdk/service/common/model"
	metastoreclient "go.mws.cloud/go-sdk/service/metastore/client"
	metastoresdk "go.mws.cloud/go-sdk/service/metastore/sdk"

	"cq-source-mws/client"
)

// catalogColumn joins a catalog role binding back to its Iceberg catalog.
const catalogColumn = "catalog_id"

func IcebergCatalogRoleBindings() *schema.Table {
	return &schema.Table{
		Name:        "mws_metastore_iceberg_catalog_role_bindings",
		Description: "Who holds which role on every Iceberg catalog",
		Resolver:    fetchIcebergCatalogRoleBindings,
		Transform:   client.TransformResource(&commonmodel.CommonRoleBindingOptionalResponse{}),
		Columns:     client.ChildColumns(catalogColumn),
	}
}

func fetchIcebergCatalogRoleBindings(ctx context.Context, meta schema.ClientMeta, parent *schema.Resource, res chan<- any) error {
	c := meta.(*client.Client)

	catalog, err := client.ParentResourceName(parent)
	if err != nil {
		return err
	}
	bindings, err := metastoresdk.NewIcebergCatalogRoleBinding(ctx, c.SDK)
	if err != nil {
		return err
	}

	req := metastoreclient.ListIcebergCatalogRoleBindingsRequest{Project: c.ProjectName, Catalog: catalog}
	return client.List(ctx, req, bindings.ListIcebergCatalogRoleBindings, res, c.Skip(serviceName))
}
