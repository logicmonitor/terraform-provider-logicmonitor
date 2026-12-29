package schemata

import (
	"strconv"
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"strings"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func EscalationChainSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"cc_destinations": {
			Type: schema.TypeList, //GoType: []*Recipient
			Elem: &schema.Resource{
				Schema: RecipientSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"destinations": {
			Type: schema.TypeList, //GoType: []*Chain
			Elem: &schema.Resource{
				Schema: ChainSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Required: true,
		},
		
		"enable_throttling": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"in_alerting": {
			Type: schema.TypeBool,
			Computed: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"throttling_alerts": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"throttling_period": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
	}
}


// Schema mapping representing the resource's respective datasource object defined in Terraform configuration
// Only difference between this and EscalationChainSchema() are the computabilty of the id field and the inclusion of a filter field for datasources
func DataSourceEscalationChainSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"cc_destinations": {
			Type: schema.TypeList, //GoType: []*Recipient
			Elem: &schema.Resource{
				Schema: RecipientSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"destinations": {
			Type: schema.TypeList, //GoType: []*Chain
			Elem: &schema.Resource{
				Schema: ChainSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"enable_throttling": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeInt,
			Computed: true,
			Optional: true,
		},
		
		"in_alerting": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"throttling_alerts": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"throttling_period": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"filter": {
			Type:     schema.TypeString,
            Optional: true,
		},
	}
}

// DataSourceEscalationChainListSchema is the schema of the plural "logicmonitor_escalation_chains" data source.
// "items" holds one read-only entry per EscalationChain matching "filter", with the same attributes as DataSourceEscalationChainSchema().
func DataSourceEscalationChainListSchema() map[string]*schema.Schema {
	itemSchema := DataSourceEscalationChainSchema()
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

// DataSourceEscalationChainAPIFieldNames maps each attribute of the plural
// "logicmonitor_escalation_chains" data source to the LogicMonitor API field
// name that is sent in the "fields" query parameter.
func DataSourceEscalationChainAPIFieldNames() map[string]string {
	return map[string]string{
		"cc_destinations": "ccDestinations",
		"description": "description",
		"destinations": "destinations",
		"enable_throttling": "enableThrottling",
		"id": "id",
		"in_alerting": "inAlerting",
		"name": "name",
		"throttling_alerts": "throttlingAlerts",
		"throttling_period": "throttlingPeriod",
	}
}

func SetEscalationChainResourceData(d *schema.ResourceData, m *models.EscalationChain) {
	d.Set("cc_destinations", setCCRecipientSubResourceData(m.CcDestinations))
	d.Set("description", m.Description)
	d.Set("destinations", SetChainSubResourceData(m.Destinations))
	d.Set("enable_throttling", m.EnableThrottling)
	d.Set("id", strconv.Itoa(int(m.ID)))
	d.Set("in_alerting", m.InAlerting)
	d.Set("name", m.Name)
	d.Set("throttling_alerts", m.ThrottlingAlerts)
	d.Set("throttling_period", m.ThrottlingPeriod)
}

func SetEscalationChainSubResourceData(m []*models.EscalationChain) (d []*map[string]interface{}) {
	for _, escalationChain := range m {
		if escalationChain != nil {
			properties := make(map[string]interface{})
			properties["cc_destinations"] = setCCRecipientSubResourceData(escalationChain.CcDestinations)
			properties["description"] = escalationChain.Description
			properties["destinations"] = SetChainSubResourceData(escalationChain.Destinations)
			properties["enable_throttling"] = escalationChain.EnableThrottling
			properties["id"] = escalationChain.ID
			properties["in_alerting"] = escalationChain.InAlerting
			properties["name"] = escalationChain.Name
			properties["throttling_alerts"] = escalationChain.ThrottlingAlerts
			properties["throttling_period"] = escalationChain.ThrottlingPeriod
			d = append(d, &properties)
		}
	}
	return
}
func setCCRecipientSubResourceData(recipients []*models.Recipient) []*map[string]interface{} {
	result := SetRecipientSubResourceData(recipients)
	for _, recipient := range result {
		// The API adds this marker to CC email addresses.
		if addr, ok := (*recipient)["addr"].(string); ok {
			(*recipient)["addr"] = strings.TrimPrefix(addr, "LMCarbonCopy")
		}
	}
	return result
}

func EscalationChainModel(d *schema.ResourceData) *models.EscalationChain {
	ccDestinations := utils.GetPropFromCCMap(d, "cc_destinations")
	description := utils.ResourceValue[string](d, "description")
    destinations := utils.GetPropFromDesMap(d, "destinations")
	enableThrottling := utils.ResourceValue[bool](d, "enable_throttling")
	id := utils.ParseIntOrZero(utils.ResourceValue[string](d, "id"))
	name := utils.ResourceValue[string](d, "name")
	throttlingAlerts := int32(utils.ResourceValue[int](d, "throttling_alerts"))
	throttlingPeriod := int32(utils.ResourceValue[int](d, "throttling_period"))
	
	return &models.EscalationChain {
		CcDestinations: ccDestinations,
		Description: description,
		Destinations: destinations,
		EnableThrottling: enableThrottling,
		ID: int32(id),
		Name: &name,
		ThrottlingAlerts: throttlingAlerts,
		ThrottlingPeriod: throttlingPeriod,
	}
}
func GetEscalationChainPropertyFields() (t []string) {
	return []string{
		"cc_destinations",
		"description",
		"destinations",
		"enable_throttling",
		"id",
		"name",
		"throttling_alerts",
		"throttling_period",
	}
}