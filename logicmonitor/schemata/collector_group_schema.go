package schemata

import (
	"strconv"
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func CollectorGroupSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"auto_balance": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"auto_balance_instance_count_threshold": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"auto_balance_strategy": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"create_on": {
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
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"highest_priority_collector_status": {
			Type: schema.TypeList, //GoType: RestHighestPriorityCollectorStatus
			Elem: &schema.Resource{
				Schema: RestHighestPriorityCollectorStatusSchema(),
			},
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
		
		"num_of_collectors": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"user_permission": {
			Type: schema.TypeString,
			Computed: true,
		},
		
	}
}


// Schema mapping representing the resource's respective datasource object defined in Terraform configuration
// Only difference between this and CollectorGroupSchema() are the computabilty of the id field and the inclusion of a filter field for datasources
func DataSourceCollectorGroupSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"auto_balance": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"auto_balance_instance_count_threshold": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"auto_balance_strategy": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"create_on": {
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
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"highest_priority_collector_status": {
			Type: schema.TypeList, //GoType: RestHighestPriorityCollectorStatus
			Elem: &schema.Resource{
				Schema: RestHighestPriorityCollectorStatusSchema(),
			},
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
		
		"num_of_collectors": {
			Type: schema.TypeInt,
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

// DataSourceCollectorGroupListSchema is the schema of the plural "logicmonitor_collector_groups" data source.
// "items" holds one read-only entry per CollectorGroup matching "filter", with the same attributes as DataSourceCollectorGroupSchema().
func DataSourceCollectorGroupListSchema() map[string]*schema.Schema {
	itemSchema := DataSourceCollectorGroupSchema()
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

// DataSourceCollectorGroupAPIFieldNames maps each attribute of the plural
// "logicmonitor_collector_groups" data source to the LogicMonitor API field
// name that is sent in the "fields" query parameter.
func DataSourceCollectorGroupAPIFieldNames() map[string]string {
	return map[string]string{
		"auto_balance": "autoBalance",
		"auto_balance_instance_count_threshold": "autoBalanceInstanceCountThreshold",
		"auto_balance_strategy": "autoBalanceStrategy",
		"create_on": "createOn",
		"custom_properties": "customProperties",
		"description": "description",
		"highest_priority_collector_status": "highestPriorityCollectorStatus",
		"id": "id",
		"name": "name",
		"num_of_collectors": "numOfCollectors",
		"user_permission": "userPermission",
	}
}

func SetCollectorGroupResourceData(d *schema.ResourceData, m *models.CollectorGroup) {
	d.Set("auto_balance", m.AutoBalance)
	d.Set("auto_balance_instance_count_threshold", m.AutoBalanceInstanceCountThreshold)
	d.Set("auto_balance_strategy", m.AutoBalanceStrategy)
	d.Set("create_on", m.CreateOn)
	d.Set("custom_properties", SetNameAndValueSubResourceData(utils.PreserveEquivalentProperties(d, "custom_properties", m.CustomProperties)))
	d.Set("description", m.Description)
	d.Set("highest_priority_collector_status", SetRestHighestPriorityCollectorStatusSubResourceData([]*models.RestHighestPriorityCollectorStatus{m.HighestPriorityCollectorStatus}))
	d.Set("id", strconv.Itoa(int(m.ID)))
	d.Set("name", m.Name)
	d.Set("num_of_collectors", m.NumOfCollectors)
	d.Set("user_permission", m.UserPermission)
}

func SetCollectorGroupSubResourceData(m []*models.CollectorGroup) (d []*map[string]interface{}) {
	for _, collectorGroup := range m {
		if collectorGroup != nil {
			properties := make(map[string]interface{})
			properties["auto_balance"] = collectorGroup.AutoBalance
			properties["auto_balance_instance_count_threshold"] = collectorGroup.AutoBalanceInstanceCountThreshold
			properties["auto_balance_strategy"] = collectorGroup.AutoBalanceStrategy
			properties["create_on"] = collectorGroup.CreateOn
			properties["custom_properties"] = SetNameAndValueSubResourceData(collectorGroup.CustomProperties)
			properties["description"] = collectorGroup.Description
			properties["highest_priority_collector_status"] = SetRestHighestPriorityCollectorStatusSubResourceData([]*models.RestHighestPriorityCollectorStatus{collectorGroup.HighestPriorityCollectorStatus})
			properties["id"] = collectorGroup.ID
			properties["name"] = collectorGroup.Name
			properties["num_of_collectors"] = collectorGroup.NumOfCollectors
			properties["user_permission"] = collectorGroup.UserPermission
			d = append(d, &properties)
		}
	}
	return
}

func CollectorGroupModel(d *schema.ResourceData) *models.CollectorGroup {
	autoBalance := utils.ResourceValue[bool](d, "auto_balance")
	autoBalanceInstanceCountThreshold := int32(utils.ResourceValue[int](d, "auto_balance_instance_count_threshold"))
	autoBalanceStrategy := utils.ResourceValue[string](d, "auto_balance_strategy")
	customProperties := utils.GetPropertiesFromResource(d, "custom_properties")
	description := utils.ResourceValue[string](d, "description")
	id := utils.ParseIntOrZero(utils.ResourceValue[string](d, "id"))
	name := utils.ResourceValue[string](d, "name")
	
	return &models.CollectorGroup {
		AutoBalance: autoBalance,
		AutoBalanceInstanceCountThreshold: autoBalanceInstanceCountThreshold,
		AutoBalanceStrategy: autoBalanceStrategy,
		CustomProperties: customProperties,
		Description: description,
		ID: int32(id),
		Name: &name,
	}
}
func GetCollectorGroupPropertyFields() (t []string) {
	return []string{
		"auto_balance",
		"auto_balance_instance_count_threshold",
		"auto_balance_strategy",
		"custom_properties",
		"description",
		"id",
		"name",
	}
}