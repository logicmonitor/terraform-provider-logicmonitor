package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func OnetimeUpgradeInfoSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"created_by": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"description": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"end_epoch": {
			Type: schema.TypeInt,
			Computed: true,
		},
		
		"level": {
			Type: schema.TypeString,
			Computed: true,
		},
		
		"major_version": {
			Type: schema.TypeInt,
			Required: true,
		},
		
		"minor_version": {
			Type: schema.TypeInt,
			Required: true,
		},
		
		"start_epoch": {
			Type: schema.TypeInt,
			Required: true,
		},
		
		"timezone": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"type": {
			Type: schema.TypeString,
			Computed: true,
		},
		
	}
}

func SetOnetimeUpgradeInfoSubResourceData(m []*models.OnetimeUpgradeInfo) (d []*map[string]interface{}) {
	for _, onetimeUpgradeInfo := range m {
		if onetimeUpgradeInfo != nil {
			properties := make(map[string]interface{})
			properties["created_by"] = onetimeUpgradeInfo.CreatedBy
			properties["description"] = onetimeUpgradeInfo.Description
			properties["end_epoch"] = onetimeUpgradeInfo.EndEpoch
			properties["level"] = onetimeUpgradeInfo.Level
			properties["major_version"] = onetimeUpgradeInfo.MajorVersion
			properties["minor_version"] = onetimeUpgradeInfo.MinorVersion
			properties["start_epoch"] = onetimeUpgradeInfo.StartEpoch
			properties["timezone"] = onetimeUpgradeInfo.Timezone
			properties["type"] = onetimeUpgradeInfo.Type
			d = append(d, &properties)
		}
	}
	return
}

func OnetimeUpgradeInfoModel(d map[string]interface{}) *models.OnetimeUpgradeInfo {
	// assume that the incoming map only contains the relevant resource data
	description := utils.StringFromMap(d, "description")
	majorVersion := int32(utils.IntFromMap(d, "major_version"))
	minorVersion := int32(utils.IntFromMap(d, "minor_version"))
	startEpoch := int64(utils.IntFromMap(d, "start_epoch"))
	timezone := utils.StringFromMap(d, "timezone")
	
	return &models.OnetimeUpgradeInfo {
		Description: description,
		MajorVersion: &majorVersion,
		MinorVersion: &minorVersion,
		StartEpoch: &startEpoch,
		Timezone: timezone,
	}
}

func GetOnetimeUpgradeInfoPropertyFields() (t []string) {
	return []string{
		"description",
		"major_version",
		"minor_version",
		"start_epoch",
		"timezone",
	}
}