package plugin

import (
	"github.com/cloudquery/plugin-sdk/v4/schema"
	"github.com/cloudquery/plugin-sdk/v4/transformers"

	"cq-source-mws/resources/alb"
	"cq-source-mws/resources/auditlogs"
	"cq-source-mws/resources/cdn"
	"cq-source-mws/resources/certmanager"
	"cq-source-mws/resources/compute"
	"cq-source-mws/resources/gpt"
	"cq-source-mws/resources/iam"
	"cq-source-mws/resources/kms"
	"cq-source-mws/resources/mclickhouse"
	"cq-source-mws/resources/metastore"
	"cq-source-mws/resources/mk8s"
	"cq-source-mws/resources/mkafka"
	"cq-source-mws/resources/mmysql"
	"cq-source-mws/resources/mpostgres"
	"cq-source-mws/resources/mvalkey"
	"cq-source-mws/resources/nlb"
	"cq-source-mws/resources/queue"
	"cq-source-mws/resources/resmanager"
	"cq-source-mws/resources/secretmanager"
	"cq-source-mws/resources/vpc"
)

func tables() schema.Tables {
	tables := schema.Tables{
		resmanager.Folders(),
		resmanager.OrganizationRoleBindings(),
		resmanager.Projects(),
		resmanager.ProjectRoleBindings(),
		compute.VirtualMachines(),
		compute.Disks(),
		compute.Snapshots(),
		compute.Images(),
		compute.DiskBackups(),
		compute.VmTypes(),
		compute.DiskTypes(),
		vpc.Networks(),
		vpc.NatGateways(),
		vpc.ExternalAddresses(),
		nlb.LoadBalancers(),
		alb.LoadBalancers(),
		alb.BackendGroups(),
		alb.HTTPRoutes(),
		alb.GRPCRoutes(),
		alb.TLSRoutes(),
		cdn.Resources(),
		cdn.CacheTasks(),
		cdn.EgressIPs(),
		mpostgres.Clusters(),
		mmysql.Clusters(),
		mvalkey.Clusters(),
		mclickhouse.Clusters(),
		mclickhouse.VmTypes(),
		mkafka.Clusters(),
		mkafka.Versions(),
		mkafka.VmTypes(),
		mk8s.Clusters(),
		mk8s.ReleaseChannels(),
		iam.ServiceAccounts(),
		iam.GlobalRoles(),
		iam.Organizations(),
		iam.UserFederations(),
		iam.WorkloadFederations(),
		kms.CryptoKeys(),
		secretmanager.Secrets(),
		certmanager.Certificates(),
		gpt.Models(),
		gpt.Deployments(),
		auditlogs.Collectors(),
		auditlogs.Storages(),
		queue.Topics(),
		queue.ConsumerGroups(),
		metastore.IcebergCatalogs(),
		metastore.IcebergRoleBindings(),
		resmanager.EnabledServices(),
		resmanager.Regions(),
		resmanager.Zones(),
	}
	if err := transformers.TransformTables(tables); err != nil {
		panic(err)
	}
	for _, t := range tables {
		schema.AddCqIDs(t)
	}
	return tables
}
