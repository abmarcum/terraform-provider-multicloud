package resources

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestAllUnifiedResourcesMetadataAndSchema(t *testing.T) {
	t.Setenv("MULTICLOUD_MOCK_MODE", "true")
	resourceFactories := map[string]func() resource.Resource{
		"multicloud_storage_bucket":      NewStorageBucketResource,
		"multicloud_virtual_machine":     NewVirtualMachineResource,
		"multicloud_virtual_network":     NewVirtualNetworkResource,
		"multicloud_subnet":              NewSubnetResource,
		"multicloud_security_group":      NewSecurityGroupResource,
		"multicloud_static_ip":           NewStaticIPResource,
		"multicloud_nat_gateway":         NewNATGatewayResource,
		"multicloud_route_table":         NewRouteTableResource,
		"multicloud_load_balancer":       NewLoadBalancerResource,
		"multicloud_db_instance":         NewDBInstanceResource,
		"multicloud_nosql_table":         NewNoSQLTableResource,
		"multicloud_kubernetes_cluster":  NewKubernetesClusterResource,
		"multicloud_container_registry":  NewContainerRegistryResource,
		"multicloud_serverless_function": NewServerlessFunctionResource,
		"multicloud_secret":              NewSecretResource,
		"multicloud_kms_key":             NewKMSKeyResource,
		"multicloud_iam_role":            NewIAMRoleResource,
		"multicloud_dns_zone":            NewDNSZoneResource,
		"multicloud_pubsub_topic":        NewPubSubTopicResource,
		"multicloud_message_queue":       NewMessageQueueResource,
		"multicloud_failover_policy":     NewFailoverPolicyResource,
		"multicloud_event_bridge":        NewEventBridgeResource,
		"multicloud_cdn_distribution":    NewCDNDistributionResource,
		"multicloud_cache_cluster":       NewCacheClusterResource,
		"multicloud_api_gateway":         NewAPIGatewayResource,
		"multicloud_data_warehouse":      NewDataWarehouseResource,
		"multicloud_vpn_gateway":         NewVPNGatewayResource,
		"multicloud_search_index":        NewSearchIndexResource,
		"multicloud_auto_scaling_group":  NewAutoScalingGroupResource,
		"multicloud_monitoring_dashboard": NewMonitoringDashboardResource,
		"multicloud_data_sync":           NewDataSyncResource,
		"multicloud_identity_federation": NewIdentityFederationResource,
		"multicloud_secret_rotator":      NewSecretRotatorResource,
		"multicloud_container_app":       NewContainerAppResource,
		"multicloud_bastion_host":        NewBastionHostResource,
		"multicloud_waf_policy":          NewWAFPolicyResource,
		"multicloud_vpc_peering":         NewVPCPeeringResource,
		"multicloud_app_config":          NewAppConfigResource,
		"multicloud_ai_endpoint":         NewAIEndpointResource,
		"multicloud_streaming_cluster":   NewStreamingClusterResource,
		"multicloud_metric_alert":        NewMetricAlertResource,
		"multicloud_log_workspace":       NewLogWorkspaceResource,
		"multicloud_graphql_api":         NewGraphQLAPIResource,
		"multicloud_dns_record":          NewDNSRecordResource,
		"multicloud_dns_health_check":    NewDNSHealthCheckResource,
		"multicloud_dns_zone_link":       NewDNSZoneLinkResource,
		"multicloud_dns_resolver":        NewDNSResolverResource,
		"multicloud_dnssec":              NewDNSSECResource,
		"multicloud_transit_gateway":     NewTransitGatewayResource,
		"multicloud_private_endpoint":    NewPrivateEndpointResource,
		"multicloud_security_center":     NewSecurityCenterResource,
		"multicloud_kms_policy":          NewKMSPolicyResource,
		"multicloud_data_pipeline":       NewDataPipelineResource,
		"multicloud_feature_store":       NewFeatureStoreResource,
		"multicloud_edge_function":       NewEdgeFunctionResource,
		"multicloud_global_anycast_ip":        NewGlobalAnycastIPResource,
		"multicloud_custom_machine_type":      NewCustomMachineTypeResource,
		"multicloud_storage_inventory_report": NewStorageInventoryReportResource,
		"multicloud_workload_identity_pool":   NewWorkloadIdentityPoolResource,
		"multicloud_storage_transfer_job":     NewStorageTransferJobResource,
		"multicloud_block_volume":             NewBlockVolumeResource,
		"multicloud_shared_filesystem":        NewSharedFilesystemResource,
		"multicloud_tls_certificate":          NewTLSCertificateResource,
		"multicloud_workflow":                 NewWorkflowResource,
		"multicloud_batch_compute":            NewBatchComputeResource,
		"multicloud_backup_vault":             NewBackupVaultResource,
		"multicloud_distributed_tracing":      NewDistributedTracingResource,
		"multicloud_budget_alert":             NewBudgetAlertResource,
		"multicloud_vector_index":             NewVectorIndexResource,
		"multicloud_service_mesh":             NewServiceMeshResource,
		"multicloud_iam_policy_binding":       NewIAMPolicyBindingResource,
		"multicloud_audit_trail":              NewAuditTrailResource,
		"multicloud_ddos_protection":          NewDDoSProtectionResource,
		"multicloud_private_ca":               NewPrivateCAResource,
		"multicloud_org_policy":               NewOrgPolicyResource,
		"multicloud_kubernetes_node_pool":     NewKubernetesNodePoolResource,
		"multicloud_gpu_cluster":              NewGPUClusterResource,
		"multicloud_vm_image":                 NewVMImageResource,
		"multicloud_cron_job":                 NewCronJobResource,
		"multicloud_spot_pool":                NewSpotPoolResource,
		"multicloud_direct_connect":           NewDirectConnectResource,
		"multicloud_flow_log":                 NewFlowLogResource,
		"multicloud_network_firewall":         NewNetworkFirewallResource,
		"multicloud_private_service":          NewPrivateServiceResource,
		"multicloud_ingress_certificate_map":  NewIngressCertificateMapResource,
		"multicloud_db_read_replica":          NewDBReadReplicaResource,
		"multicloud_graph_database":           NewGraphDatabaseResource,
		"multicloud_timeseries_db":            NewTimeseriesDBResource,
		"multicloud_storage_lifecycle_policy": NewStorageLifecyclePolicyResource,
		"multicloud_backup_plan":              NewBackupPlanResource,
		"multicloud_data_catalog":             NewDataCatalogResource,
		"multicloud_email_service":            NewEmailServiceResource,
		"multicloud_notification_channel":     NewNotificationChannelResource,
		"multicloud_synthetic_canary":         NewSyntheticCanaryResource,
		"multicloud_ai_guardrail":             NewAIGuardrailResource,
		"multicloud_model_registry":           NewModelRegistryResource,
	}

	ctx := context.Background()

	for expectedTypeName, factory := range resourceFactories {
		t.Run(expectedTypeName, func(t *testing.T) {
			r := factory()

			// 1. Validate Metadata
			metaReq := resource.MetadataRequest{ProviderTypeName: "multicloud"}
			metaResp := &resource.MetadataResponse{}
			r.Metadata(ctx, metaReq, metaResp)

			if metaResp.TypeName != expectedTypeName {
				t.Errorf("Metadata TypeName = %s; want %s", metaResp.TypeName, expectedTypeName)
			}

			// 2. Validate Schema
			schemaReq := resource.SchemaRequest{}
			schemaResp := &resource.SchemaResponse{}
			r.Schema(ctx, schemaReq, schemaResp)

			if schemaResp.Schema.Attributes == nil {
				t.Fatalf("Schema attributes for %s is nil", expectedTypeName)
			}

			// Ensure mandatory 'id' attribute exists
			if _, ok := schemaResp.Schema.Attributes["id"]; !ok {
				t.Errorf("Resource %s missing required 'id' attribute in schema", expectedTypeName)
			}
		})
	}
}
