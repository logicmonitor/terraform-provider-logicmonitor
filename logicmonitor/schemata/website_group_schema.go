package schemata

import (
	"strconv"
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func WebsiteGroupSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"disable_alerting": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"full_path": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"has_websites_disabled": {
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
		
		"num_of_direct_sub_groups": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"num_of_direct_websites": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"num_of_websites": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"parent_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"properties": {
			Type: schema.TypeSet,
			Elem: &schema.Resource{
				Schema: NameAndValueSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Set: utils.HashNameAndValue,
			Optional: true,
		},
		
		"stop_monitoring": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"test_location": {
			Type: schema.TypeList, //GoType: WebsiteLocation 
            Elem: &schema.Resource{
				Schema: WebsiteLocationSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"user_permission": {
			Type: schema.TypeString,
			Computed: true,
		},
		
	}
}


// Schema mapping representing the resource's respective datasource object defined in Terraform configuration
// Only difference between this and WebsiteGroupSchema() are the computabilty of the id field and the inclusion of a filter field for datasources
func DataSourceWebsiteGroupSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"disable_alerting": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"full_path": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"has_websites_disabled": {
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
		
		"num_of_direct_sub_groups": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"num_of_direct_websites": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"num_of_websites": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"parent_id": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"properties": {
			Type: schema.TypeList, //GoType: []*NameAndValue
			Elem: &schema.Resource{
				Schema: NameAndValueSchema(),
			},
			ConfigMode: schema.SchemaConfigModeAttr,
			Optional: true,
		},
		
		"stop_monitoring": {
			Type: schema.TypeBool,
			Optional: true,
		},
		
		"test_location": {
			Type: schema.TypeList, //GoType: WebsiteLocation
			Elem: &schema.Resource{
				Schema: WebsiteLocationSchema(),
			},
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

// DataSourceWebsiteGroupListSchema is the schema of the plural "logicmonitor_website_groups" data source.
// "items" holds one read-only entry per WebsiteGroup matching "filter", with the same attributes as DataSourceWebsiteGroupSchema().
func DataSourceWebsiteGroupListSchema() map[string]*schema.Schema {
	itemSchema := DataSourceWebsiteGroupSchema()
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

// DataSourceWebsiteGroupAPIFieldNames maps each attribute of the plural
// "logicmonitor_website_groups" data source to the LogicMonitor API field
// name that is sent in the "fields" query parameter.
func DataSourceWebsiteGroupAPIFieldNames() map[string]string {
	return map[string]string{
		"description": "description",
		"disable_alerting": "disableAlerting",
		"full_path": "fullPath",
		"has_websites_disabled": "hasWebsitesDisabled",
		"id": "id",
		"name": "name",
		"num_of_direct_sub_groups": "numOfDirectSubGroups",
		"num_of_direct_websites": "numOfDirectWebsites",
		"num_of_websites": "numOfWebsites",
		"parent_id": "parentId",
		"properties": "properties",
		"stop_monitoring": "stopMonitoring",
		"test_location": "testLocation",
		"user_permission": "userPermission",
	}
}

func SetWebsiteGroupResourceData(d *schema.ResourceData, m *models.WebsiteGroup) {
	d.Set("description", m.Description)
	d.Set("disable_alerting", m.DisableAlerting)
	d.Set("full_path", m.FullPath)
	d.Set("has_websites_disabled", m.HasWebsitesDisabled)
	d.Set("id", strconv.Itoa(int(m.ID)))
	d.Set("name", m.Name)
	d.Set("num_of_direct_sub_groups", m.NumOfDirectSubGroups)
	d.Set("num_of_direct_websites", m.NumOfDirectWebsites)
	d.Set("num_of_websites", m.NumOfWebsites)
	d.Set("parent_id", m.ParentID)
	d.Set("properties", SetNameAndValueSubResourceData(utils.PreserveEquivalentProperties(d, "properties", m.Properties)))
	d.Set("stop_monitoring", m.StopMonitoring)
	d.Set("test_location", SetWebsiteLocationSubResourceData([]*models.WebsiteLocation{m.TestLocation}))
	d.Set("user_permission", m.UserPermission)
}

func SetWebsiteGroupSubResourceData(m []*models.WebsiteGroup) (d []*map[string]interface{}) {
	for _, websiteGroup := range m {
		if websiteGroup != nil {
			properties := make(map[string]interface{})
			properties["description"] = websiteGroup.Description
			properties["disable_alerting"] = websiteGroup.DisableAlerting
			properties["full_path"] = websiteGroup.FullPath
			properties["has_websites_disabled"] = websiteGroup.HasWebsitesDisabled
			properties["id"] = websiteGroup.ID
			properties["name"] = websiteGroup.Name
			properties["num_of_direct_sub_groups"] = websiteGroup.NumOfDirectSubGroups
			properties["num_of_direct_websites"] = websiteGroup.NumOfDirectWebsites
			properties["num_of_websites"] = websiteGroup.NumOfWebsites
			properties["parent_id"] = websiteGroup.ParentID
			properties["properties"] = SetNameAndValueSubResourceData(websiteGroup.Properties)
			properties["stop_monitoring"] = websiteGroup.StopMonitoring
			properties["test_location"] = SetWebsiteLocationSubResourceData([]*models.WebsiteLocation{websiteGroup.TestLocation})
			properties["user_permission"] = websiteGroup.UserPermission
			d = append(d, &properties)
		}
	}
	return
}

func WebsiteGroupModel(d *schema.ResourceData) *models.WebsiteGroup {
	description := utils.ResourceValue[string](d, "description")
	disableAlerting := utils.ResourceValue[bool](d, "disable_alerting")
	id := utils.ParseIntOrZero(utils.ResourceValue[string](d, "id"))
	name := utils.ResourceValue[string](d, "name")
	parentID := int32(utils.ResourceValue[int](d, "parent_id"))
	properties := utils.GetPropertiesFromResource(d, "properties")
	stopMonitoring := utils.ResourceValue[bool](d, "stop_monitoring")
    testLocation := utils.GetPropFromLocationMap(d, "test_location")

	          
	
	return &models.WebsiteGroup {
		Description: description,
		DisableAlerting: disableAlerting,
		ID: int32(id),
		Name: &name,
		ParentID: parentID,
		Properties: properties,
		StopMonitoring: stopMonitoring,
		TestLocation: testLocation,
	}
}
func GetWebsiteGroupPropertyFields() (t []string) {
	return []string{
		"description",
		"disable_alerting",
		"id",
		"name",
		"parent_id",
		"properties",
		"stop_monitoring",
		"test_location",
	}
}