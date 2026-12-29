package schemata

import (
	"strconv"
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DashboardSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"full_name": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"group_full_path": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"group_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"group_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"owner": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"sharable": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"template": {
			Type: schema.TypeString, //GoType: interface{}
			DiffSuppressFunc: utils.SuppressEquivalentJSON,
			Optional: true,
		},
		
		"user_permission": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"widget_tokens": {
			Type: schema.TypeList, //GoType: []*WidgetToken
			Elem: &schema.Resource{
				Schema: WidgetTokenSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"widgets_config": {
			Type: schema.TypeMap, //GoType: interface{}
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
			Optional: true,
		},
		
	}
}


// Schema mapping representing the resource's respective datasource object defined in Terraform configuration
// Only difference between this and DashboardSchema() are the computabilty of the id field and the inclusion of a filter field for datasources
func DataSourceDashboardSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"full_name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"group_full_path": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"group_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"group_name": {
			Type: schema.TypeString,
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
		
		"owner": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"sharable": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"template": {
			Type: schema.TypeString, //GoType: interface{}
			DiffSuppressFunc: utils.SuppressEquivalentJSON,
			Optional: true,
		},
		
		"user_permission": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"widget_tokens": {
			Type: schema.TypeList, //GoType: []*WidgetToken
			Elem: &schema.Resource{
				Schema: WidgetTokenSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"widgets_config": {
			Type: schema.TypeMap, //GoType: interface{}
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
			Optional: true,
		},
		
		"filter": {
			Type:     schema.TypeString,
            Optional: true,
		},
	}
}

// DataSourceDashboardListSchema is the schema of the plural "logicmonitor_dashboards" data source.
// "items" holds one read-only entry per Dashboard matching "filter", with the same attributes as DataSourceDashboardSchema().
func DataSourceDashboardListSchema() map[string]*schema.Schema {
	itemSchema := DataSourceDashboardSchema()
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

// DataSourceDashboardAPIFieldNames maps each attribute of the plural
// "logicmonitor_dashboards" data source to the LogicMonitor API field
// name that is sent in the "fields" query parameter.
func DataSourceDashboardAPIFieldNames() map[string]string {
	return map[string]string{
		"description": "description",
		"full_name": "fullName",
		"group_full_path": "groupFullPath",
		"group_id": "groupId",
		"group_name": "groupName",
		"id": "id",
		"name": "name",
		"owner": "owner",
		"sharable": "sharable",
		"template": "template",
		"user_permission": "userPermission",
		"widget_tokens": "widgetTokens",
		"widgets_config": "widgetsConfig",
	}
}

func SetDashboardResourceData(d *schema.ResourceData, m *models.Dashboard) {
	d.Set("description", m.Description)
	d.Set("full_name", m.FullName)
	d.Set("group_full_path", m.GroupFullPath)
	d.Set("group_id", m.GroupID)
	d.Set("group_name", m.GroupName)
	d.Set("id", strconv.Itoa(int(m.ID)))
	d.Set("name", m.Name)
	d.Set("owner", m.Owner)
	d.Set("sharable", m.Sharable)
	if m.Template != nil {
		d.Set("template", utils.FlattenJSONToString(m.Template))
	}
	d.Set("user_permission", m.UserPermission)
	d.Set("widget_tokens", SetWidgetTokenSubResourceData(m.WidgetTokens))
	d.Set("widgets_config", m.WidgetsConfig)
}

func SetDashboardSubResourceData(m []*models.Dashboard) (d []*map[string]interface{}) {
	for _, dashboard := range m {
		if dashboard != nil {
			properties := make(map[string]interface{})
			properties["description"] = dashboard.Description
			properties["full_name"] = dashboard.FullName
			properties["group_full_path"] = dashboard.GroupFullPath
			properties["group_id"] = dashboard.GroupID
			properties["group_name"] = dashboard.GroupName
			properties["id"] = dashboard.ID
			properties["name"] = dashboard.Name
			properties["owner"] = dashboard.Owner
			properties["sharable"] = dashboard.Sharable
			properties["template"] = utils.FlattenJSONToString(dashboard.Template)
			properties["user_permission"] = dashboard.UserPermission
			properties["widget_tokens"] = SetWidgetTokenSubResourceData(dashboard.WidgetTokens)
			properties["widgets_config"] = dashboard.WidgetsConfig
			d = append(d, &properties)
		}
	}
	return
}

func DashboardModel(d *schema.ResourceData) *models.Dashboard {
	description := utils.ResourceValue[string](d, "description")
	groupID := int32(utils.ResourceValue[int](d, "group_id"))
	groupName := utils.ResourceValue[string](d, "group_name")
	id := utils.ParseIntOrZero(utils.ResourceValue[string](d, "id"))
	name := utils.ResourceValue[string](d, "name")
	owner := utils.ResourceValue[string](d, "owner")
	sharable := utils.ResourceValue[bool](d, "sharable")
	template := utils.ExpandJSONString(utils.ResourceValue[string](d, "template"))
	widgetTokens := utils.GetPropFromWTMap(d, "widget_tokens")
	widgetsConfig := d.Get("widgets_config")
	
	return &models.Dashboard {
		Description: description,
		GroupID: groupID,
		GroupName: groupName,
		ID: int32(id),
		Name: &name,
		Owner: owner,
		Sharable: sharable,
		Template: template,
		WidgetTokens: widgetTokens,
		WidgetsConfig: widgetsConfig,
	}
}
func GetDashboardPropertyFields() (t []string) {
	return []string{
		"description",
		"group_id",
		"group_name",
		"id",
		"name",
		"owner",
		"sharable",
		"template",
		"widget_tokens",
		"widgets_config",
	}
}