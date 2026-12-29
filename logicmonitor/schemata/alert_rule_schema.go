package schemata

import (
	"strconv"
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)
func normalizeAlertRuleEscalatingChain(v interface{}) interface{} {
	if v == nil {
		return map[string]interface{}{}
	}
	return v
}

func AlertRuleSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"datapoint": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"datasource": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"device_groups": {
			Type: schema.TypeSet,
			Elem:     &schema.Schema{Type: schema.TypeString},
			Set:      schema.HashString,
			Required: true,
		},
		
		"devices": {
			Type: schema.TypeSet,
			Elem:     &schema.Schema{Type: schema.TypeString},
			Set:      schema.HashString,
			Required: true,
		},
		
		"escalating_chain": {
			Type: schema.TypeMap, //GoType: interface{}
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
			Computed: true,
		},
		
		"escalating_chain_id": {
			Type: schema.TypeInt,
			Required: true,
		},
		
		"escalation_interval": {
			Type: schema.TypeInt,
			Required: true,
		},
		
		"id": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"instance": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"level_str": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"priority": {
			Type: schema.TypeInt,
			Required: true,
		},
		
		"resource_properties": {
			Type: schema.TypeList, //GoType: []*DeviceProperty
			Elem: &schema.Resource{
				Schema: DevicePropertySchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"send_anomaly_suppressed_alert": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"suppress_alert_ack_sdt": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"suppress_alert_clear": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
	}
}


// Schema mapping representing the resource's respective datasource object defined in Terraform configuration
// Only difference between this and AlertRuleSchema() are the computabilty of the id field and the inclusion of a filter field for datasources
func DataSourceAlertRuleSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"datapoint": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"datasource": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"device_groups": {
			Type: schema.TypeSet,
			Elem:     &schema.Schema{Type: schema.TypeString},
			Set:      schema.HashString,
			Optional: true,
		},
		
		"devices": {
			Type: schema.TypeSet,
			Elem:     &schema.Schema{Type: schema.TypeString},
			Set:      schema.HashString,
			Optional: true,
		},
		
		"escalating_chain": {
			Type: schema.TypeMap, //GoType: interface{}
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
			Optional: true,
		},
		
		"escalating_chain_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"escalation_interval": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeInt,
			Computed: true,
			Optional: true,
		},
		
		"instance": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"level_str": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"priority": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"resource_properties": {
			Type: schema.TypeList, //GoType: []*DeviceProperty
			Elem: &schema.Resource{
				Schema: DevicePropertySchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"send_anomaly_suppressed_alert": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"suppress_alert_ack_sdt": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"suppress_alert_clear": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"filter": {
			Type:     schema.TypeString,
            Optional: true,
		},
	}
}

// DataSourceAlertRuleListSchema is the schema of the plural "logicmonitor_alert_rules" data source.
// "items" holds one read-only entry per AlertRule matching "filter", with the same attributes as DataSourceAlertRuleSchema().
func DataSourceAlertRuleListSchema() map[string]*schema.Schema {
	itemSchema := DataSourceAlertRuleSchema()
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

// DataSourceAlertRuleAPIFieldNames maps each attribute of the plural
// "logicmonitor_alert_rules" data source to the LogicMonitor API field
// name that is sent in the "fields" query parameter.
func DataSourceAlertRuleAPIFieldNames() map[string]string {
	return map[string]string{
		"datapoint": "datapoint",
		"datasource": "datasource",
		"device_groups": "deviceGroups",
		"devices": "devices",
		"escalating_chain": "escalatingChain",
		"escalating_chain_id": "escalatingChainId",
		"escalation_interval": "escalationInterval",
		"id": "id",
		"instance": "instance",
		"level_str": "levelStr",
		"name": "name",
		"priority": "priority",
		"resource_properties": "resourceProperties",
		"send_anomaly_suppressed_alert": "sendAnomalySuppressedAlert",
		"suppress_alert_ack_sdt": "suppressAlertAckSdt",
		"suppress_alert_clear": "suppressAlertClear",
	}
}

func SetAlertRuleResourceData(d *schema.ResourceData, m *models.AlertRule) {
	d.Set("datapoint", m.Datapoint)
	d.Set("datasource", m.Datasource)
	d.Set("device_groups", m.DeviceGroups)
	d.Set("devices", m.Devices)
	d.Set("escalating_chain", normalizeAlertRuleEscalatingChain(m.EscalatingChain))
	d.Set("escalating_chain_id", m.EscalatingChainID)
	d.Set("escalation_interval", m.EscalationInterval)
	d.Set("id", strconv.Itoa(int(m.ID)))
	d.Set("instance", m.Instance)
	d.Set("level_str", m.LevelStr)
	d.Set("name", m.Name)
	d.Set("priority", m.Priority)
	d.Set("resource_properties", SetDevicePropertySubResourceData(m.ResourceProperties))
	d.Set("send_anomaly_suppressed_alert", m.SendAnomalySuppressedAlert)
	d.Set("suppress_alert_ack_sdt", m.SuppressAlertAckSdt)
	d.Set("suppress_alert_clear", m.SuppressAlertClear)
}

func SetAlertRuleSubResourceData(m []*models.AlertRule) (d []*map[string]interface{}) {
	for _, alertRule := range m {
		if alertRule != nil {
			properties := make(map[string]interface{})
			properties["datapoint"] = alertRule.Datapoint
			properties["datasource"] = alertRule.Datasource
			properties["device_groups"] = alertRule.DeviceGroups
			properties["devices"] = alertRule.Devices
			properties["escalating_chain"] = normalizeAlertRuleEscalatingChain(alertRule.EscalatingChain)
			properties["escalating_chain_id"] = alertRule.EscalatingChainID
			properties["escalation_interval"] = alertRule.EscalationInterval
			properties["id"] = alertRule.ID
			properties["instance"] = alertRule.Instance
			properties["level_str"] = alertRule.LevelStr
			properties["name"] = alertRule.Name
			properties["priority"] = alertRule.Priority
			properties["resource_properties"] = SetDevicePropertySubResourceData(alertRule.ResourceProperties)
			properties["send_anomaly_suppressed_alert"] = alertRule.SendAnomalySuppressedAlert
			properties["suppress_alert_ack_sdt"] = alertRule.SuppressAlertAckSdt
			properties["suppress_alert_clear"] = alertRule.SuppressAlertClear
			d = append(d, &properties)
		}
	}
	return
}

func AlertRuleModel(d *schema.ResourceData) *models.AlertRule {
	datapoint := utils.ResourceValue[string](d, "datapoint")
	datasource := utils.ResourceValue[string](d, "datasource")
	deviceGroups := utils.StringSliceFromValue(d.Get("device_groups"))
	devices := utils.StringSliceFromValue(d.Get("devices"))
	escalatingChainID := int32(utils.ResourceValue[int](d, "escalating_chain_id"))
	escalationInterval := int32(utils.ResourceValue[int](d, "escalation_interval"))
	id := utils.ParseIntOrZero(utils.ResourceValue[string](d, "id"))
	instance := utils.ResourceValue[string](d, "instance")
	levelStr := utils.ResourceValue[string](d, "level_str")
	name := utils.ResourceValue[string](d, "name")
	priority := int32(utils.ResourceValue[int](d, "priority"))
	resourceProperties := utils.GetResourceProperties(utils.InterfaceSliceFromValue(d.Get("resource_properties")))
	sendAnomalySuppressedAlert := utils.ResourceValue[bool](d, "send_anomaly_suppressed_alert")
	suppressAlertAckSdt := utils.ResourceValue[bool](d, "suppress_alert_ack_sdt")
	suppressAlertClear := utils.ResourceValue[bool](d, "suppress_alert_clear")
	
	return &models.AlertRule {
		Datapoint: &datapoint,
		Datasource: &datasource,
		DeviceGroups: deviceGroups,
		Devices: devices,
		EscalatingChainID: &escalatingChainID,
		EscalationInterval: &escalationInterval,
		ID: int32(id),
		Instance: &instance,
		LevelStr: levelStr,
		Name: &name,
		Priority: &priority,
		ResourceProperties: resourceProperties,
		SendAnomalySuppressedAlert: sendAnomalySuppressedAlert,
		SuppressAlertAckSdt: suppressAlertAckSdt,
		SuppressAlertClear: suppressAlertClear,
	}
}
func GetAlertRulePropertyFields() (t []string) {
	return []string{
		"datapoint",
		"datasource",
		"device_groups",
		"devices",
		"escalating_chain_id",
		"escalation_interval",
		"id",
		"instance",
		"level_str",
		"name",
		"priority",
		"resource_properties",
		"send_anomaly_suppressed_alert",
		"suppress_alert_ack_sdt",
		"suppress_alert_clear",
	}
}