package resources

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"terraform-provider-logicmonitor/client"
	"terraform-provider-logicmonitor/logicmonitor/utils"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

/*
logicmonitor_eventsource: an EventSource (/setting/eventsources). Requests go through PolymorphicREST (raw JSON), like the
widget resource; there are no swagger models for EventSources.
Updates are PATCHes of the changed attributes only: the API keeps every field a PATCH does not name (a PUT blanks them),
so the collector-specific fields this resource does not model (dimension, num, query, ...) survive an apply.
*/

var eventsourceStrings = map[string]string{
	"name":                   "name",
	"description":            "description",
	"group":                  "group",
	"tags":                   "tags",
	"technology":             "technology",
	"applies_to":             "appliesTo",
	"collector":              "collector",
	"script_type":            "scriptType",
	"groovy_script":          "groovyScript",
	"windows_script":         "windowsScript",
	"linux_script":           "linuxScript",
	"windows_cmdline":        "windowsCmdline",
	"linux_cmdline":          "linuxCmdline",
	"alert_level":            "alertLevel",
	"alert_subject_template": "alertSubjectTemplate",
	"alert_body_template":    "alertBodyTemplate",
}

var eventsourceInts = map[string]string{
	"schedule":             "schedule",
	"alert_effective_ival": "alertEffectiveIval",
}

var eventsourceBools = map[string]string{
	"suppress_duplicates_es": "suppressDuplicatesES",
	"clear_after_ack":        "clearAfterAck",
}

// Eventsource is logicmonitor_eventsource.
func Eventsource() *schema.Resource {
	optional := func(t schema.ValueType, desc string) *schema.Schema {
		return &schema.Schema{Type: t, Optional: true, Description: desc}
	}
	optComputed := func(t schema.ValueType, desc string) *schema.Schema {
		return &schema.Schema{Type: t, Optional: true, Computed: true, Description: desc}
	}
	notEmpty := func(v interface{}, k string) ([]string, []error) {
		if v.(string) == "" {
			return nil, []error{fmt.Errorf("%s must not be empty", k)}
		}
		return nil, nil
	}
	return &schema.Resource{
		CreateContext: createEventsource,
		ReadContext:   readEventsource,
		UpdateContext: updateEventsource,
		DeleteContext: func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
			_, err := m.(*client.LogicMonitorRESTAPI).PolymorphicREST(ctx, http.MethodDelete, "/setting/eventsources/"+d.Id(), nil)
			if err != nil && !utils.IsNotFoundError(err) {
				return diag.Errorf("unexpected: %s", err)
			}
			d.SetId("")
			return nil
		},
		Importer: &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		Schema: map[string]*schema.Schema{
			"name":                   {Type: schema.TypeString, Required: true, ValidateFunc: notEmpty},
			"collector":              {Type: schema.TypeString, Required: true, ValidateFunc: notEmpty, Description: "The collector type, e.g. scriptevent, wineventlog, awshealth"},
			"description":            optional(schema.TypeString, "The description"),
			"group":                  optional(schema.TypeString, "The group the EventSource is in"),
			"tags":                   optional(schema.TypeString, "Comma-separated tags"),
			"technology":             optional(schema.TypeString, "The technical notes"),
			"applies_to":             optional(schema.TypeString, "The AppliesTo expression"),
			"script_type":            optComputed(schema.TypeString, "embed (Groovy) or powerShell, for script collectors"),
			"groovy_script":          optional(schema.TypeString, "The Groovy script (script_type embed)"),
			"windows_script":         optional(schema.TypeString, "The PowerShell script"),
			"linux_script":           optional(schema.TypeString, "The Linux script"),
			"windows_cmdline":        optional(schema.TypeString, "The Windows command line"),
			"linux_cmdline":          optional(schema.TypeString, "The Linux command line"),
			"alert_level":            optComputed(schema.TypeString, "warn, error, critical, or doMapping"),
			"alert_subject_template": optional(schema.TypeString, "The alert subject template"),
			"alert_body_template":    optional(schema.TypeString, "The alert body template"),
			"schedule":               optComputed(schema.TypeInt, "How often the script runs, in seconds"),
			"alert_effective_ival":   {Type: schema.TypeInt, Optional: true, Default: 60, Description: "Minutes an event alert stays active (5-5760)"},
			"suppress_duplicates_es": optComputed(schema.TypeBool, "Suppress duplicate events"),
			"clear_after_ack":        optComputed(schema.TypeBool, "Clear the alert once it is acknowledged"),
			"filters": {Type: schema.TypeList, Optional: true, Description: "Event filters, in order",
				Elem: &schema.Resource{Schema: map[string]*schema.Schema{
					"name":     {Type: schema.TypeString, Required: true},
					"operator": {Type: schema.TypeString, Required: true},
					"value":    {Type: schema.TypeString, Optional: true},
					"comment":  {Type: schema.TypeString, Optional: true},
				}}},
			"access_group_ids": {Type: schema.TypeList, Optional: true, Computed: true, Description: "The access group ids",
				Elem: &schema.Schema{Type: schema.TypeInt}},
		},
	}
}

// eventsourceBody builds the request body from the attributes include accepts.
func eventsourceBody(d *schema.ResourceData, include func(attr string) bool) map[string]interface{} {
	body := map[string]interface{}{}
	for attr, key := range eventsourceStrings {
		if include(attr) {
			body[key] = d.Get(attr).(string)
		}
	}
	// numbers and booleans are sent whenever included, 0 and false too
	for attr, key := range eventsourceInts {
		if include(attr) {
			body[key] = d.Get(attr).(int)
		}
	}
	for attr, key := range eventsourceBools {
		if include(attr) {
			body[key] = d.Get(attr).(bool)
		}
	}
	if include("filters") {
		filters := []interface{}{}
		for _, v := range d.Get("filters").([]interface{}) {
			f := v.(map[string]interface{})
			filters = append(filters, map[string]interface{}{"name": f["name"], "operator": f["operator"], "value": f["value"], "comment": f["comment"]})
		}
		body["filters"] = filters
	}
	if include("access_group_ids") {
		if v, ok := d.GetOk("access_group_ids"); ok {
			body["accessGroupIds"] = v.([]interface{})
		}
	}
	return body
}

// eventsourceComputed are the attributes with a LogicMonitor default: on create they are sent only when configured.
var eventsourceComputed = map[string]bool{"script_type": true, "alert_level": true, "schedule": true,
	"suppress_duplicates_es": true, "clear_after_ack": true}

func createEventsource(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	body := eventsourceBody(d, func(attr string) bool {
		if eventsourceComputed[attr] {
			return !d.GetRawConfig().GetAttr(attr).IsNull()
		}
		return true
	})
	resp, err := m.(*client.LogicMonitorRESTAPI).PolymorphicREST(ctx, http.MethodPost, "/setting/eventsources", body)
	if err != nil {
		return diag.Errorf("unexpected: %s", err)
	}
	id, _ := resp["id"].(float64)
	d.SetId(strconv.Itoa(int(id)))
	return readEventsource(ctx, d, m)
}

func updateEventsource(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	body := eventsourceBody(d, func(attr string) bool { return d.HasChange(attr) })
	if len(body) > 0 {
		_, err := m.(*client.LogicMonitorRESTAPI).PolymorphicREST(ctx, http.MethodPatch, "/setting/eventsources/"+d.Id(), body)
		if err != nil {
			return diag.Errorf("unexpected: %s", err)
		}
	}
	return readEventsource(ctx, d, m)
}

func readEventsource(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	es, err := m.(*client.LogicMonitorRESTAPI).PolymorphicREST(ctx, http.MethodGet, "/setting/eventsources/"+d.Id(), nil)
	if err != nil {
		if utils.IsNotFoundError(err) {
			d.SetId("")
			return nil
		}
		return diag.Errorf("unexpected: %s", err)
	}
	for attr, key := range eventsourceStrings {
		s, _ := es[key].(string)
		d.Set(attr, s)
	}
	for attr, key := range eventsourceInts {
		f, _ := es[key].(float64)
		d.Set(attr, int(f))
	}
	for attr, key := range eventsourceBools {
		b, _ := es[key].(bool)
		d.Set(attr, b)
	}
	// filter ids are not kept: LogicMonitor gives the filters new ids on every update
	filters := []interface{}{}
	l, _ := es["filters"].([]interface{})
	for _, v := range l {
		f, _ := v.(map[string]interface{})
		filters = append(filters, map[string]interface{}{"name": f["name"], "operator": f["operator"], "value": f["value"], "comment": f["comment"]})
	}
	d.Set("filters", filters)
	ids := []int{}
	g, _ := es["accessGroupIds"].([]interface{})
	for _, v := range g {
		f, _ := v.(float64)
		ids = append(ids, int(f))
	}
	d.Set("access_group_ids", ids)
	return nil
}
