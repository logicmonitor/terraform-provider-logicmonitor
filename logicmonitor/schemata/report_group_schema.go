package schemata

import (
	"strconv"
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ReportGroupSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"matched_report_count": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Required: true,
		},
		
		"reports_count": {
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
// Only difference between this and ReportGroupSchema() are the computabilty of the id field and the inclusion of a filter field for datasources
func DataSourceReportGroupSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"id": {
			Type: schema.TypeInt,
			Computed: true,
			Optional: true,
		},
		
		"matched_report_count": {
			Type: schema.TypeInt,
			Optional: true,
		},
		
		"name": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"reports_count": {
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

// DataSourceReportGroupListSchema is the schema of the plural "logicmonitor_report_groups" data source.
// "items" holds one read-only entry per ReportGroup matching "filter", with the same attributes as DataSourceReportGroupSchema().
func DataSourceReportGroupListSchema() map[string]*schema.Schema {
	itemSchema := DataSourceReportGroupSchema()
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

// DataSourceReportGroupAPIFieldNames maps each attribute of the plural
// "logicmonitor_report_groups" data source to the LogicMonitor API field
// name that is sent in the "fields" query parameter.
func DataSourceReportGroupAPIFieldNames() map[string]string {
	return map[string]string{
		"description": "description",
		"id": "id",
		"matched_report_count": "matchedReportCount",
		"name": "name",
		"reports_count": "reportsCount",
		"user_permission": "userPermission",
	}
}

func SetReportGroupResourceData(d *schema.ResourceData, m *models.ReportGroup) {
	d.Set("description", m.Description)
	d.Set("id", strconv.Itoa(int(m.ID)))
	d.Set("matched_report_count", m.MatchedReportCount)
	d.Set("name", m.Name)
	d.Set("reports_count", m.ReportsCount)
	d.Set("user_permission", m.UserPermission)
}

func SetReportGroupSubResourceData(m []*models.ReportGroup) (d []*map[string]interface{}) {
	for _, reportGroup := range m {
		if reportGroup != nil {
			properties := make(map[string]interface{})
			properties["description"] = reportGroup.Description
			properties["id"] = reportGroup.ID
			properties["matched_report_count"] = reportGroup.MatchedReportCount
			properties["name"] = reportGroup.Name
			properties["reports_count"] = reportGroup.ReportsCount
			properties["user_permission"] = reportGroup.UserPermission
			d = append(d, &properties)
		}
	}
	return
}

func ReportGroupModel(d *schema.ResourceData) *models.ReportGroup {
	description := utils.ResourceValue[string](d, "description")
	id := utils.ParseIntOrZero(utils.ResourceValue[string](d, "id"))
	name := utils.ResourceValue[string](d, "name")
	
	return &models.ReportGroup {
		Description: description,
		ID: int32(id),
		Name: &name,
	}
}
func GetReportGroupPropertyFields() (t []string) {
	return []string{
		"description",
		"id",
		"name",
	}
}