package schemata

import (
	"terraform-provider-logicmonitor/logicmonitor/utils"
	"terraform-provider-logicmonitor/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func AlertFiltersSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"acked": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"anomaly": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"chain": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"cleared": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_point": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"data_source": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"dependency_role": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"dependency_routing_state": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"group": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"host": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"instance": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"is_escalation": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"is_historical_sdt": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"keyword": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"rule": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"sdted": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"severity": {
			Type: schema.TypeString,
			Optional: true,
		},
		
		"suppression_type": {
			Type: schema.TypeString,
			Optional: true,
		},
		
	}
}

func SetAlertFiltersSubResourceData(m []*models.AlertFilters) (d []*map[string]interface{}) {
	for _, alertFilters := range m {
		if alertFilters != nil {
			properties := make(map[string]interface{})
			properties["acked"] = alertFilters.Acked
			properties["anomaly"] = alertFilters.Anomaly
			properties["chain"] = alertFilters.Chain
			properties["cleared"] = alertFilters.Cleared
			properties["data_point"] = alertFilters.DataPoint
			properties["data_source"] = alertFilters.DataSource
			properties["dependency_role"] = alertFilters.DependencyRole
			properties["dependency_routing_state"] = alertFilters.DependencyRoutingState
			properties["group"] = alertFilters.Group
			properties["host"] = alertFilters.Host
			properties["instance"] = alertFilters.Instance
			properties["is_escalation"] = alertFilters.IsEscalation
			properties["is_historical_sdt"] = alertFilters.IsHistoricalSdt
			properties["keyword"] = alertFilters.Keyword
			properties["rule"] = alertFilters.Rule
			properties["sdted"] = alertFilters.Sdted
			properties["severity"] = alertFilters.Severity
			properties["suppression_type"] = alertFilters.SuppressionType
			d = append(d, &properties)
		}
	}
	return
}

func AlertFiltersModel(d map[string]interface{}) *models.AlertFilters {
	// assume that the incoming map only contains the relevant resource data
	acked := utils.StringFromMap(d, "acked")
	anomaly := utils.StringFromMap(d, "anomaly")
	chain := utils.StringFromMap(d, "chain")
	cleared := utils.StringFromMap(d, "cleared")
	dataPoint := utils.StringFromMap(d, "data_point")
	dataSource := utils.StringFromMap(d, "data_source")
	dependencyRole := utils.StringFromMap(d, "dependency_role")
	dependencyRoutingState := utils.StringFromMap(d, "dependency_routing_state")
	group := utils.StringFromMap(d, "group")
	host := utils.StringFromMap(d, "host")
	instance := utils.StringFromMap(d, "instance")
	isEscalation := utils.StringFromMap(d, "is_escalation")
	isHistoricalSdt := utils.StringFromMap(d, "is_historical_sdt")
	keyword := utils.StringFromMap(d, "keyword")
	rule := utils.StringFromMap(d, "rule")
	sdted := utils.StringFromMap(d, "sdted")
	severity := utils.StringFromMap(d, "severity")
	suppressionType := utils.StringFromMap(d, "suppression_type")
	
	return &models.AlertFilters {
		Acked: acked,
		Anomaly: anomaly,
		Chain: chain,
		Cleared: cleared,
		DataPoint: dataPoint,
		DataSource: dataSource,
		DependencyRole: dependencyRole,
		DependencyRoutingState: dependencyRoutingState,
		Group: group,
		Host: host,
		Instance: instance,
		IsEscalation: isEscalation,
		IsHistoricalSdt: isHistoricalSdt,
		Keyword: keyword,
		Rule: rule,
		Sdted: sdted,
		Severity: severity,
		SuppressionType: suppressionType,
	}
}

func GetAlertFiltersPropertyFields() (t []string) {
	return []string{
		"acked",
		"anomaly",
		"chain",
		"cleared",
		"data_point",
		"data_source",
		"dependency_role",
		"dependency_routing_state",
		"group",
		"host",
		"instance",
		"is_escalation",
		"is_historical_sdt",
		"keyword",
		"rule",
		"sdted",
		"severity",
		"suppression_type",
	}
}