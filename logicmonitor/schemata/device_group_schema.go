package schemata

import (
	"strconv"
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"strings"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DeviceGroupSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"applies_to": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"aws_regions_info": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"aws_test_result": {
			Type: schema.TypeList, //GoType: AwsAccountTestResult
			Elem: &schema.Resource{
				Schema: AwsAccountTestResultSchema(),
			},
			Computed: true,
		},
		
		"aws_test_result_code": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"azure_regions_info": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"azure_test_result": {
			Type: schema.TypeList, //GoType: AzureAccountTestResult
			Elem: &schema.Resource{
				Schema: AzureAccountTestResultSchema(),
			},
			Computed: true,
		},
		
		"azure_test_result_code": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"created_on": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"custom_properties": {
			Type: schema.TypeSet,
			Elem: &schema.Resource{
				Schema: NameAndValueSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Set: utils.HashNameAndValue,
			Optional: true,
		},
		
		"default_auto_balanced_collector_group_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"default_collector_description": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"default_collector_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"disable_alerting": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"effective_alert_enabled": {
			Type: schema.TypeBool,
			Computed: true,
		},
		
		"enable_netflow": {
		Description: "Enables NetFlow for the device group. Cannot be true when parent_id is 1.",
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"extra": {
			Type: schema.TypeList, //GoType: CloudAccountExtra
			Elem: &schema.Resource{
				Schema: CloudAccountExtraSchema(),
			},
			Optional: true,
		},
		
		"full_path": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"gcp_regions_info": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"gcp_test_result": {
			Type: schema.TypeList, //GoType: GcpAccountTestResult
			Elem: &schema.Resource{
				Schema: GcpAccountTestResultSchema(),
			},
			Computed: true,
		},
		
		"gcp_test_result_code": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"group_status": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"group_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"has_netflow_enabled_devices": {
			Type: schema.TypeBool,
			Computed: true,
		},
		
		"id": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"num_of_a_w_s_devices": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"num_of_azure_devices": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"num_of_direct_devices": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"num_of_direct_sub_groups": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"num_of_gcp_devices": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"num_of_hosts": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"parent_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"saas_test_result": {
			Type: schema.TypeList, //GoType: SaasAccountTestResult
			Elem: &schema.Resource{
				Schema: SaasAccountTestResultSchema(),
			},
			Computed: true,
		},
		
		"sub_groups": {
			Type: schema.TypeList, //GoType: []*DeviceGroupData
			Elem: &schema.Resource{
				Schema: DeviceGroupDataSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Computed: true,
		},
		
		"user_permission": {
			Type: schema.TypeString,
			Computed: true,
		},
		
	}
}


// Schema mapping representing the resource's respective datasource object defined in Terraform configuration
// Only difference between this and DeviceGroupSchema() are the computabilty of the id field and the inclusion of a filter field for datasources
func DataSourceDeviceGroupSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"applies_to": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"aws_regions_info": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"aws_test_result": {
			Type: schema.TypeList, //GoType: AwsAccountTestResult
			Elem: &schema.Resource{
				Schema: AwsAccountTestResultSchema(),
			},
			Optional: true,
		},
		
		"aws_test_result_code": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"azure_regions_info": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"azure_test_result": {
			Type: schema.TypeList, //GoType: AzureAccountTestResult
			Elem: &schema.Resource{
				Schema: AzureAccountTestResultSchema(),
			},
			Optional: true,
		},
		
		"azure_test_result_code": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"created_on": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"custom_properties": {
			Type: schema.TypeList, //GoType: []*NameAndValue
			Elem: &schema.Resource{
				Schema: NameAndValueSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"default_auto_balanced_collector_group_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"default_collector_description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"default_collector_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"disable_alerting": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"effective_alert_enabled": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"enable_netflow": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"extra": {
			Type: schema.TypeList, //GoType: CloudAccountExtra
			Elem: &schema.Resource{
				Schema: CloudAccountExtraSchema(),
			},
			Optional: true,
		},
		
		"full_path": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"gcp_regions_info": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"gcp_test_result": {
			Type: schema.TypeList, //GoType: GcpAccountTestResult
			Elem: &schema.Resource{
				Schema: GcpAccountTestResultSchema(),
			},
			Optional: true,
		},
		
		"gcp_test_result_code": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"group_status": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"group_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"has_netflow_enabled_devices": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeInt,
			Computed: true,
			Optional: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"num_of_a_w_s_devices": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"num_of_azure_devices": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"num_of_direct_devices": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"num_of_direct_sub_groups": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"num_of_gcp_devices": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"num_of_hosts": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"parent_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"saas_test_result": {
			Type: schema.TypeList, //GoType: SaasAccountTestResult
			Elem: &schema.Resource{
				Schema: SaasAccountTestResultSchema(),
			},
			Optional: true,
		},
		
		"sub_groups": {
			Type: schema.TypeList, //GoType: []*DeviceGroupData
			Elem: &schema.Resource{
				Schema: DeviceGroupDataSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"user_permission": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"filter": {
			Type:     schema.TypeString,
            Optional: true,
		},
	}
}

// DataSourceDeviceGroupListSchema is the schema of the plural "logicmonitor_device_groups" data source.
// "items" holds one read-only entry per DeviceGroup matching "filter", with the same attributes as DataSourceDeviceGroupSchema().
func DataSourceDeviceGroupListSchema() map[string]*schema.Schema {
	itemSchema := DataSourceDeviceGroupSchema()
	delete(itemSchema, "filter")

	return map[string]*schema.Schema{
		"filter": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"page_size": {
			Type:     schema.TypeInt,
			Optional: true,
			Default:  300,
		},
		"total": {
			Type:     schema.TypeInt,
			Computed: true,
		},
		"fields": {
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: utils.FieldNameValidator(itemSchema),
			},
		},
		"max_response_mb": {
			Type:         schema.TypeInt,
			Optional:     true,
			Default:      utils.DefaultMaxResponseMB,
			ValidateFunc: utils.ValidateIntRange(1, utils.MaxResponseMB),
		},
		"count_only": {
			Type:          schema.TypeBool,
			Optional:      true,
			Default:       false,
			ConflictsWith: []string{"fields"},
		},
		"items": {
			Type:     schema.TypeList,
			Computed: true,
			Elem:     &schema.Resource{Schema: ComputedOnlySchema(itemSchema)},
		},
	}
}

// DataSourceDeviceGroupAPIFieldNames maps each attribute of the plural
// "logicmonitor_device_groups" data source to the LogicMonitor API field
// name that is sent in the "fields" query parameter.
func DataSourceDeviceGroupAPIFieldNames() map[string]string {
	return map[string]string{
		"applies_to": "appliesTo",
		"aws_regions_info": "awsRegionsInfo",
		"aws_test_result": "awsTestResult",
		"aws_test_result_code": "awsTestResultCode",
		"azure_regions_info": "azureRegionsInfo",
		"azure_test_result": "azureTestResult",
		"azure_test_result_code": "azureTestResultCode",
		"created_on": "createdOn",
		"custom_properties": "customProperties",
		"default_auto_balanced_collector_group_id": "defaultAutoBalancedCollectorGroupId",
		"default_collector_description": "defaultCollectorDescription",
		"default_collector_id": "defaultCollectorId",
		"description": "description",
		"disable_alerting": "disableAlerting",
		"effective_alert_enabled": "effectiveAlertEnabled",
		"enable_netflow": "enableNetflow",
		"extra": "extra",
		"full_path": "fullPath",
		"gcp_regions_info": "gcpRegionsInfo",
		"gcp_test_result": "gcpTestResult",
		"gcp_test_result_code": "gcpTestResultCode",
		"group_status": "groupStatus",
		"group_type": "groupType",
		"has_netflow_enabled_devices": "hasNetflowEnabledDevices",
		"id": "id",
		"name": "name",
		"num_of_a_w_s_devices": "numOfAWSDevices",
		"num_of_azure_devices": "numOfAzureDevices",
		"num_of_direct_devices": "numOfDirectDevices",
		"num_of_direct_sub_groups": "numOfDirectSubGroups",
		"num_of_gcp_devices": "numOfGcpDevices",
		"num_of_hosts": "numOfHosts",
		"parent_id": "parentId",
		"saas_test_result": "saasTestResult",
		"sub_groups": "subGroups",
		"user_permission": "userPermission",
	}
}

func SetDeviceGroupResourceData(d *schema.ResourceData, m *models.DeviceGroup) {
	d.Set("applies_to", m.AppliesTo)
	d.Set("aws_regions_info", m.AwsRegionsInfo)
	d.Set("aws_test_result", SetAwsAccountTestResultSubResourceData([]*models.AwsAccountTestResult{m.AwsTestResult}))
	d.Set("aws_test_result_code", m.AwsTestResultCode)
	d.Set("azure_regions_info", m.AzureRegionsInfo)
	d.Set("azure_test_result", SetAzureAccountTestResultSubResourceData([]*models.AzureAccountTestResult{m.AzureTestResult}))
	d.Set("azure_test_result_code", m.AzureTestResultCode)
	d.Set("created_on", m.CreatedOn)
	d.Set("custom_properties", SetNameAndValueSubResourceData(utils.PreserveEquivalentProperties(d, "custom_properties", filterDeviceGroupCustomProperties(m.GroupType, m.CustomProperties))))
	d.Set("default_auto_balanced_collector_group_id", m.DefaultAutoBalancedCollectorGroupID)
	d.Set("default_collector_description", m.DefaultCollectorDescription)
	d.Set("default_collector_id", m.DefaultCollectorID)
	d.Set("description", m.Description)
	d.Set("disable_alerting", m.DisableAlerting)
	d.Set("effective_alert_enabled", m.EffectiveAlertEnabled)
	d.Set("enable_netflow", m.EnableNetflow)
	d.Set("extra", SetCloudAccountExtraSubResourceData([]*models.CloudAccountExtra{m.Extra}))
	d.Set("full_path", m.FullPath)
	d.Set("gcp_regions_info", m.GcpRegionsInfo)
	d.Set("gcp_test_result", SetGcpAccountTestResultSubResourceData([]*models.GcpAccountTestResult{m.GcpTestResult}))
	d.Set("gcp_test_result_code", m.GcpTestResultCode)
	d.Set("group_status", m.GroupStatus)
	d.Set("group_type", m.GroupType)
	d.Set("has_netflow_enabled_devices", m.HasNetflowEnabledDevices)
	d.Set("id", strconv.Itoa(int(m.ID)))
	d.Set("name", m.Name)
	d.Set("num_of_a_w_s_devices", m.NumOfAWSDevices)
	d.Set("num_of_azure_devices", m.NumOfAzureDevices)
	d.Set("num_of_direct_devices", m.NumOfDirectDevices)
	d.Set("num_of_direct_sub_groups", m.NumOfDirectSubGroups)
	d.Set("num_of_gcp_devices", m.NumOfGcpDevices)
	d.Set("num_of_hosts", m.NumOfHosts)
	d.Set("parent_id", m.ParentID)
	d.Set("saas_test_result", SetSaasAccountTestResultSubResourceData([]*models.SaasAccountTestResult{m.SaasTestResult}))
	d.Set("sub_groups", SetDeviceGroupDataSubResourceData(m.SubGroups))
	d.Set("user_permission", m.UserPermission)
}

func SetDeviceGroupSubResourceData(m []*models.DeviceGroup) (d []*map[string]interface{}) {
	for _, deviceGroup := range m {
		if deviceGroup != nil {
			properties := make(map[string]interface{})
			properties["applies_to"] = deviceGroup.AppliesTo
			properties["aws_regions_info"] = deviceGroup.AwsRegionsInfo
			properties["aws_test_result"] = SetAwsAccountTestResultSubResourceData([]*models.AwsAccountTestResult{deviceGroup.AwsTestResult})
			properties["aws_test_result_code"] = deviceGroup.AwsTestResultCode
			properties["azure_regions_info"] = deviceGroup.AzureRegionsInfo
			properties["azure_test_result"] = SetAzureAccountTestResultSubResourceData([]*models.AzureAccountTestResult{deviceGroup.AzureTestResult})
			properties["azure_test_result_code"] = deviceGroup.AzureTestResultCode
			properties["created_on"] = deviceGroup.CreatedOn
				properties["custom_properties"] = SetNameAndValueSubResourceData(filterDeviceGroupCustomProperties(deviceGroup.GroupType, deviceGroup.CustomProperties))
			properties["default_auto_balanced_collector_group_id"] = deviceGroup.DefaultAutoBalancedCollectorGroupID
			properties["default_collector_description"] = deviceGroup.DefaultCollectorDescription
			properties["default_collector_id"] = deviceGroup.DefaultCollectorID
			properties["description"] = deviceGroup.Description
			properties["disable_alerting"] = deviceGroup.DisableAlerting
			properties["effective_alert_enabled"] = deviceGroup.EffectiveAlertEnabled
			properties["enable_netflow"] = deviceGroup.EnableNetflow
			properties["extra"] = SetCloudAccountExtraSubResourceData([]*models.CloudAccountExtra{deviceGroup.Extra})
			properties["full_path"] = deviceGroup.FullPath
			properties["gcp_regions_info"] = deviceGroup.GcpRegionsInfo
			properties["gcp_test_result"] = SetGcpAccountTestResultSubResourceData([]*models.GcpAccountTestResult{deviceGroup.GcpTestResult})
			properties["gcp_test_result_code"] = deviceGroup.GcpTestResultCode
			properties["group_status"] = deviceGroup.GroupStatus
			properties["group_type"] = deviceGroup.GroupType
			properties["has_netflow_enabled_devices"] = deviceGroup.HasNetflowEnabledDevices
			properties["id"] = deviceGroup.ID
			properties["name"] = deviceGroup.Name
			properties["num_of_a_w_s_devices"] = deviceGroup.NumOfAWSDevices
			properties["num_of_azure_devices"] = deviceGroup.NumOfAzureDevices
			properties["num_of_direct_devices"] = deviceGroup.NumOfDirectDevices
			properties["num_of_direct_sub_groups"] = deviceGroup.NumOfDirectSubGroups
			properties["num_of_gcp_devices"] = deviceGroup.NumOfGcpDevices
			properties["num_of_hosts"] = deviceGroup.NumOfHosts
			properties["parent_id"] = deviceGroup.ParentID
			properties["saas_test_result"] = SetSaasAccountTestResultSubResourceData([]*models.SaasAccountTestResult{deviceGroup.SaasTestResult})
			properties["sub_groups"] = SetDeviceGroupDataSubResourceData(deviceGroup.SubGroups)
			properties["user_permission"] = deviceGroup.UserPermission
			d = append(d, &properties)
		}
	}
	return
}
func isCloudRootGroupType(groupType string) bool {
	gt := strings.ToLower(groupType)
	return strings.Contains(gt, "awsroot") || strings.Contains(gt, "azureroot") || strings.Contains(gt, "gcproot") || strings.Contains(gt, "ociroot")
}

func isInjectedCloudCustomProperty(name string) bool {
	n := strings.ToLower(name)
	return strings.HasPrefix(n, "azure.") || strings.HasPrefix(n, "aws.") || strings.HasPrefix(n, "gcp.") || strings.HasPrefix(n, "oci.")
}

func filterDeviceGroupCustomProperties(groupType string, customProperties []*models.NameAndValue) []*models.NameAndValue {
	if !isCloudRootGroupType(groupType) {
		return customProperties
	}

	filtered := make([]*models.NameAndValue, 0, len(customProperties))
	for _, customProperty := range customProperties {
		if customProperty == nil || customProperty.Name == nil {
			continue
		}
		if isInjectedCloudCustomProperty(*customProperty.Name) {
			continue
		}
		filtered = append(filtered, customProperty)
	}

	return filtered
}

func DeviceGroupModel(d *schema.ResourceData) *models.DeviceGroup {
	appliesTo := utils.ResourceValue[string](d, "applies_to")
	customProperties := utils.GetPropertiesFromResource(d, "custom_properties")
	defaultAutoBalancedCollectorGroupID := int32(utils.ResourceValue[int](d, "default_auto_balanced_collector_group_id"))
	defaultCollectorID := int32(utils.ResourceValue[int](d, "default_collector_id"))
	description := utils.ResourceValue[string](d, "description")
	disableAlerting := utils.ResourceValue[bool](d, "disable_alerting")
	enableNetflow := utils.ResourceValue[bool](d, "enable_netflow")
	var extra *models.CloudAccountExtra = nil
	if extraList := utils.InterfaceSliceFromValue(d.Get("extra")); len(extraList) > 0 {
		extra = CloudAccountExtraModel(utils.MapFromValue(extraList[0]))
	}
	groupType := utils.ResourceValue[string](d, "group_type")
	id := utils.ParseIntOrZero(utils.ResourceValue[string](d, "id"))
	name := utils.ResourceValue[string](d, "name")
	parentID := int32(utils.ResourceValue[int](d, "parent_id"))
	
	return &models.DeviceGroup {
		AppliesTo: appliesTo,
		CustomProperties: customProperties,
		DefaultAutoBalancedCollectorGroupID: defaultAutoBalancedCollectorGroupID,
		DefaultCollectorID: defaultCollectorID,
		Description: description,
		DisableAlerting: disableAlerting,
		EnableNetflow: enableNetflow,
		Extra: extra,
		GroupType: groupType,
		ID: int32(id),
		Name: &name,
		ParentID: parentID,
	}
}
func GetDeviceGroupPropertyFields() (t []string) {
	return []string{
		"applies_to",
		"custom_properties",
		"default_auto_balanced_collector_group_id",
		"default_collector_id",
		"description",
		"disable_alerting",
		"enable_netflow",
		"extra",
		"group_type",
		"id",
		"name",
		"parent_id",
	}
}