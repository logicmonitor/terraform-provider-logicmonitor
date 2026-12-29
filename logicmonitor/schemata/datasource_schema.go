package schemata

import (
	"strconv"
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DatasourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"access_group_ids": {
			Type: schema.TypeList, //GoType: []int32
			Elem: &schema.Schema{
                 Type: schema.TypeInt,
            },
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"access_groups": {
			Type: schema.TypeList, //GoType: []*AccessGroup
			Elem: &schema.Resource{
				Schema: AccessGroupSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"applies_to": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"audit_version": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"auto_discovery_config": {
			Type: schema.TypeList, //GoType: AutoDiscoveryConfiguration
			Elem: &schema.Resource{
				Schema: AutoDiscoveryConfigurationSchema(),
			},
			Optional: true,
		},
		
		"checksum": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"collect_interval": {
			Type: schema.TypeInt,
			Required: true,
		},
		
		"collect_method": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"collector_attribute": {
			Type: schema.TypeList, //GoType: CollectorAttribute 
            Elem: &schema.Resource{
				Schema: CollectorAttributeSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Required: true,
		},
		
		"data_points": {
			Type: schema.TypeList, //GoType: []*DataPoint
			Elem: &schema.Resource{
				Schema: DataPointSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"display_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"enable_auto_discovery": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"enable_eri_discovery": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"eri_discovery_config": {
			Type: schema.TypeList, //GoType: ScriptERIDiscoveryAttributeV2
			Elem: &schema.Resource{
				Schema: ScriptERIDiscoveryAttributeV2Schema(),
			},
			Optional: true,
		},
		
		"eri_discovery_interval": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"group": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"has_multi_instances": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"installation_metadata": {
			Type: schema.TypeList, //GoType: IntegrationMetadata
			Elem: &schema.Resource{
				Schema: IntegrationMetadataSchema(),
			},
			Computed: true,
		},
		
		"lineage_id": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"payload_version": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"tags": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"technology": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"use_wild_value_as_uuid": {
			Type: schema.TypeBool,
			Computed: true,
		},
		
		"version": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"collector_script": {
			Type:             schema.TypeList,
			Optional:         true,
			Computed:         true,
			MaxItems:         1,
			DiffSuppressFunc: utils.SuppressCollectorScriptIfOmitted,
			Elem: &schema.Resource{
				Schema: utils.CollectorScriptSchema(),
			},
		},
		"collector_attribute_extras": {
			Type:      schema.TypeString,
			Computed:  true,
			Sensitive: true,
		},
		"discovery_method_extras": {
			Type:      schema.TypeString,
			Computed:  true,
			Sensitive: true,
		},
	}
}


// Schema mapping representing the resource's respective datasource object defined in Terraform configuration
// Only difference between this and DatasourceSchema() are the computabilty of the id field and the inclusion of a filter field for datasources
func DataSourceDatasourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"access_group_ids": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"access_groups": {
			Type: schema.TypeList, //GoType: []*AccessGroup
			Elem: &schema.Resource{
				Schema: AccessGroupSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"applies_to": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"audit_version": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"auto_discovery_config": {
			Type: schema.TypeList, //GoType: AutoDiscoveryConfiguration
			Elem: &schema.Resource{
				Schema: AutoDiscoveryConfigurationSchema(),
			},
			Optional: true,
		},
		
		"checksum": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"collect_interval": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"collect_method": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"collector_attribute": {
			Type: schema.TypeList, //GoType: CollectorAttribute
			Elem: &schema.Resource{
				Schema: CollectorAttributeSchema(),
			},
			Optional: true,
		},
		
		"data_points": {
			Type: schema.TypeList, //GoType: []*DataPoint
			Elem: &schema.Resource{
				Schema: DataPointSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"display_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"enable_auto_discovery": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"enable_eri_discovery": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"eri_discovery_config": {
			Type: schema.TypeList, //GoType: ScriptERIDiscoveryAttributeV2
			Elem: &schema.Resource{
				Schema: ScriptERIDiscoveryAttributeV2Schema(),
			},
			Optional: true,
		},
		
		"eri_discovery_interval": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"group": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"has_multi_instances": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeInt,
			Computed: true,
			Optional: true,
		},
		
		"installation_metadata": {
			Type: schema.TypeList, //GoType: IntegrationMetadata
			Elem: &schema.Resource{
				Schema: IntegrationMetadataSchema(),
			},
			Optional: true,
		},
		
		"lineage_id": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"payload_version": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"tags": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"technology": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"use_wild_value_as_uuid": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"version": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"collector_script": {
			Type:     schema.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &schema.Resource{
				Schema: utils.CollectorScriptSchema(),
			},
		},
		"collector_attribute_extras": {
			Type:      schema.TypeString,
			Optional:  true,
			Sensitive: true,
		},
		"discovery_method_extras": {
			Type:      schema.TypeString,
			Optional:  true,
			Sensitive: true,
		},
		"filter": {
			Type:     schema.TypeString,
            Optional: true,
		},
	}
}

// DataSourceDatasourceListSchema is the schema of the plural "logicmonitor_datasources" data source.
// "items" holds one read-only entry per Datasource matching "filter", with the same attributes as DataSourceDatasourceSchema().
func DataSourceDatasourceListSchema() map[string]*schema.Schema {
	itemSchema := DataSourceDatasourceSchema()
	delete(itemSchema, "filter")
	itemSchema["access_group_ids"] = &schema.Schema{Type: schema.TypeList, Elem: &schema.Schema{Type: schema.TypeInt}}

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

// DataSourceDatasourceAPIFieldNames maps each attribute of the plural
// "logicmonitor_datasources" data source to the LogicMonitor API field
// name that is sent in the "fields" query parameter.
func DataSourceDatasourceAPIFieldNames() map[string]string {
	return map[string]string{
		"access_group_ids": "accessGroupIds",
		"access_groups": "accessGroups",
		"applies_to": "appliesTo",
		"audit_version": "auditVersion",
		"auto_discovery_config": "autoDiscoveryConfig",
		"checksum": "checksum",
		"collect_interval": "collectInterval",
		"collect_method": "collectMethod",
		"collector_attribute": "collectorAttribute",
		"data_points": "dataPoints",
		"description": "description",
		"display_name": "displayName",
		"enable_auto_discovery": "enableAutoDiscovery",
		"enable_eri_discovery": "enableEriDiscovery",
		"eri_discovery_config": "eriDiscoveryConfig",
		"eri_discovery_interval": "eriDiscoveryInterval",
		"group": "group",
		"has_multi_instances": "hasMultiInstances",
		"id": "id",
		"installation_metadata": "installationMetadata",
		"lineage_id": "lineageId",
		"name": "name",
		"payload_version": "payloadVersion",
		"tags": "tags",
		"technology": "technology",
		"use_wild_value_as_uuid": "useWildValueAsUUID",
		"version": "version",
		"collector_script": "collectorAttribute",
		"collector_attribute_extras": "collectorAttribute",
		"discovery_method_extras": "autoDiscoveryConfig",
	}
}

func SetDatasourceResourceData(d *schema.ResourceData, m *models.Datasource) {
	d.Set("access_group_ids", m.AccessGroupIds)
	d.Set("access_groups", SetAccessGroupSubResourceData(m.AccessGroups))
	d.Set("applies_to", m.AppliesTo)
	d.Set("audit_version", m.AuditVersion)
	d.Set("auto_discovery_config", SetAutoDiscoveryConfigurationSubResourceData([]*models.AutoDiscoveryConfiguration{m.AutoDiscoveryConfig}))
	d.Set("discovery_method_extras", utils.DiscoveryMethodExtras(m.AutoDiscoveryConfig))
	d.Set("checksum", m.Checksum)
	d.Set("collect_interval", m.CollectInterval)
	d.Set("collect_method", m.CollectMethod)
	utils.SetDatasourceCollectorAttributeState(d, m.CollectorAttribute)
	d.Set("data_points", SetDataPointSubResourceData(m.DataPoints))
	d.Set("description", m.Description)
	d.Set("display_name", m.DisplayName)
	d.Set("enable_auto_discovery", m.EnableAutoDiscovery)
	d.Set("enable_eri_discovery", m.EnableEriDiscovery)
	d.Set("eri_discovery_config", SetScriptERIDiscoveryAttributeV2SubResourceData([]*models.ScriptERIDiscoveryAttributeV2{m.EriDiscoveryConfig}))
	d.Set("eri_discovery_interval", m.EriDiscoveryInterval)
	d.Set("group", m.Group)
	d.Set("has_multi_instances", m.HasMultiInstances)
	d.Set("id", strconv.Itoa(int(m.ID)))
	d.Set("installation_metadata", SetIntegrationMetadataSubResourceData([]*models.IntegrationMetadata{m.InstallationMetadata}))
	d.Set("lineage_id", m.LineageID)
	d.Set("name", m.Name)
	d.Set("payload_version", m.PayloadVersion)
	d.Set("tags", m.Tags)
	d.Set("technology", m.Technology)
	d.Set("use_wild_value_as_uuid", m.UseWildValueAsUUID)
	d.Set("version", m.Version)
}

func SetDatasourceSubResourceData(m []*models.Datasource) (d []*map[string]interface{}) {
	for _, datasource := range m {
		if datasource != nil {
			properties := make(map[string]interface{})
			properties["access_group_ids"] = datasource.AccessGroupIds
			properties["access_groups"] = SetAccessGroupSubResourceData(datasource.AccessGroups)
			properties["applies_to"] = datasource.AppliesTo
			properties["audit_version"] = datasource.AuditVersion
			properties["auto_discovery_config"] = SetAutoDiscoveryConfigurationSubResourceData([]*models.AutoDiscoveryConfiguration{datasource.AutoDiscoveryConfig})
			properties["discovery_method_extras"] = utils.DiscoveryMethodExtras(datasource.AutoDiscoveryConfig)
			properties["checksum"] = datasource.Checksum
			properties["collect_interval"] = datasource.CollectInterval
			properties["collect_method"] = datasource.CollectMethod
			properties["collector_attribute"] = SetCollectorAttributeSubResourceData([]*models.CollectorAttribute{datasource.CollectorAttribute})
			collectorScript, collectorExtras := utils.DatasourceCollectorAttributeProperties(datasource.CollectorAttribute)
			properties["collector_script"] = collectorScript
			properties["collector_attribute_extras"] = collectorExtras
			properties["data_points"] = SetDataPointSubResourceData(datasource.DataPoints)
			properties["description"] = datasource.Description
			properties["display_name"] = datasource.DisplayName
			properties["enable_auto_discovery"] = datasource.EnableAutoDiscovery
			properties["enable_eri_discovery"] = datasource.EnableEriDiscovery
			properties["eri_discovery_config"] = SetScriptERIDiscoveryAttributeV2SubResourceData([]*models.ScriptERIDiscoveryAttributeV2{datasource.EriDiscoveryConfig})
			properties["eri_discovery_interval"] = datasource.EriDiscoveryInterval
			properties["group"] = datasource.Group
			properties["has_multi_instances"] = datasource.HasMultiInstances
			properties["id"] = datasource.ID
			properties["installation_metadata"] = SetIntegrationMetadataSubResourceData([]*models.IntegrationMetadata{datasource.InstallationMetadata})
			properties["lineage_id"] = datasource.LineageID
			properties["name"] = datasource.Name
			properties["payload_version"] = datasource.PayloadVersion
			properties["tags"] = datasource.Tags
			properties["technology"] = datasource.Technology
			properties["use_wild_value_as_uuid"] = datasource.UseWildValueAsUUID
			properties["version"] = datasource.Version
			d = append(d, &properties)
		}
	}
	return
}

func DatasourceModel(d *schema.ResourceData) *models.Datasource {
	accessGroupIds := utils.ConvertSetToInt32Slice(d.Get("access_group_ids"))
     accessGroupsTempSlice := utils.InterfaceSliceFromValue(d.Get("access_groups"))
    accessGroups := []*models.AccessGroup{}
    for _, val := range accessGroupsTempSlice {
        if m, ok := val.(map[string]interface{}); ok {
            accessGroups = append(accessGroups, AccessGroupModel(m))
        }
    }
	appliesTo := utils.ResourceValue[string](d, "applies_to")
	var autoDiscoveryConfig *models.AutoDiscoveryConfiguration = nil
	if autoDiscoveryConfigList := utils.InterfaceSliceFromValue(d.Get("auto_discovery_config")); len(autoDiscoveryConfigList) > 0 {
		autoDiscoveryConfig = AutoDiscoveryConfigurationModel(utils.MapFromValue(autoDiscoveryConfigList[0]))
	}
	utils.ApplyDiscoveryMethodExtras(autoDiscoveryConfig, utils.ResourceValue[string](d, "discovery_method_extras"))
	collectInterval := int32(utils.ResourceValue[int](d, "collect_interval"))
	collectMethod := utils.ResourceValue[string](d, "collect_method")
	collectorAttribute := utils.DatasourceCollectorAttributeModel(d)
	dataPoints := utils.GetPropFromDatapoint(d, "data_points")
	description := utils.ResourceValue[string](d, "description")
	displayName := utils.ResourceValue[string](d, "display_name")
	enableAutoDiscovery := utils.ResourceValue[bool](d, "enable_auto_discovery")
	enableEriDiscovery := utils.ResourceValue[bool](d, "enable_eri_discovery")
	var eriDiscoveryConfig *models.ScriptERIDiscoveryAttributeV2 = nil
	if eriDiscoveryConfigList := utils.InterfaceSliceFromValue(d.Get("eri_discovery_config")); len(eriDiscoveryConfigList) > 0 {
		eriDiscoveryConfig = ScriptERIDiscoveryAttributeV2Model(utils.MapFromValue(eriDiscoveryConfigList[0]))
	}
	eriDiscoveryInterval := int32(utils.ResourceValue[int](d, "eri_discovery_interval"))
	group := utils.ResourceValue[string](d, "group")
	hasMultiInstances := utils.ResourceValue[bool](d, "has_multi_instances")
	id := utils.ParseIntOrZero(utils.ResourceValue[string](d, "id"))
	name := utils.ResourceValue[string](d, "name")
	tags := utils.ResourceValue[string](d, "tags")
	technology := utils.ResourceValue[string](d, "technology")
	
	return &models.Datasource {
		AccessGroupIds: accessGroupIds,
		AccessGroups: accessGroups,
		AppliesTo: appliesTo,
		AutoDiscoveryConfig: autoDiscoveryConfig,
		CollectInterval: &collectInterval,
		CollectMethod: &collectMethod,
		CollectorAttribute: collectorAttribute,
		DataPoints: dataPoints,
		Description: description,
		DisplayName: displayName,
		EnableAutoDiscovery: enableAutoDiscovery,
		EnableEriDiscovery: enableEriDiscovery,
		EriDiscoveryConfig: eriDiscoveryConfig,
		EriDiscoveryInterval: eriDiscoveryInterval,
		Group: group,
		HasMultiInstances: hasMultiInstances,
		ID: int32(id),
		Name: &name,
		Tags: tags,
		Technology: technology,
	}
}
func GetDatasourcePropertyFields() (t []string) {
	return []string{
		"access_group_ids",
		"access_groups",
		"applies_to",
		"auto_discovery_config",
		"collect_interval",
		"collect_method",
		"collector_attribute",
		"collector_script",
		"data_points",
		"description",
		"display_name",
		"enable_auto_discovery",
		"enable_eri_discovery",
		"eri_discovery_config",
		"eri_discovery_interval",
		"group",
		"has_multi_instances",
		"id",
		"name",
		"tags",
		"technology",
	}
}