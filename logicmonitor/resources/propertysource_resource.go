package resources

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"terraform-provider-logicmonitor/client"
	"terraform-provider-logicmonitor/logicmonitor/utils"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

/*
logicmonitor_propertysource: a PropertySource (/setting/propertyrules). Requests go through PolymorphicREST (raw JSON),
like the widget resource; there are no swagger models for PropertySources.
Updates are PATCHes of the changed attributes only: the API keeps every field a PATCH does not name (a PUT blanks them),
so fields this resource does not model (scheduleOption, lineageId, ...) survive an apply.
*/

// propertysourceStrings maps string attributes to their API fields.
var propertysourceStrings = map[string]string{
	"name":            "name",
	"description":     "description",
	"group":           "group",
	"tags":            "tags",
	"technology":      "technology",
	"applies_to":      "appliesTo",
	"script_type":     "scriptType",
	"groovy_script":   "groovyScript",
	"windows_script":  "windowsScript",
	"linux_script":    "linuxScript",
	"windows_cmdline": "windowsCmdline",
	"linux_cmdline":   "linuxCmdline",
}

// propertysourceInts maps int attributes to their API fields.
var propertysourceInts = map[string]string{
	"interval":  "interval",
	"data_type": "dataType",
}

// Propertysource is logicmonitor_propertysource.
func Propertysource() *schema.Resource {
	optional := func(t schema.ValueType, desc string) *schema.Schema {
		return &schema.Schema{Type: t, Optional: true, Description: desc}
	}
	optComputed := func(t schema.ValueType, desc string) *schema.Schema {
		return &schema.Schema{Type: t, Optional: true, Computed: true, Description: desc}
	}
	return &schema.Resource{
		CreateContext: createPropertysource,
		ReadContext:   readPropertysource,
		UpdateContext: updatePropertysource,
		DeleteContext: func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
			_, err := m.(*client.LogicMonitorRESTAPI).PolymorphicREST(ctx, http.MethodDelete, "/setting/propertyrules/"+d.Id(), nil)
			if err != nil && !utils.IsNotFoundError(err) {
				return diag.Errorf("unexpected: %s", err)
			}
			d.SetId("")
			return nil
		},
		Importer: &schema.ResourceImporter{StateContext: schema.ImportStatePassthroughContext},
		Schema: map[string]*schema.Schema{
			"name":        {Type: schema.TypeString, Required: true, ValidateFunc: stringNotEmpty},
			"description": optional(schema.TypeString, "The description"),
			"group":       optional(schema.TypeString, "The group the PropertySource is in"),
			// LogicMonitor stores the tags sorted
			"tags": {Type: schema.TypeString, Optional: true, Description: "Comma-separated tags",
				DiffSuppressFunc: func(_, old, new string, _ *schema.ResourceData) bool { return sortedTags(old) == sortedTags(new) }},
			"technology":      optional(schema.TypeString, "The technical notes"),
			"applies_to":      optional(schema.TypeString, "The AppliesTo expression"),
			"script_type":     {Type: schema.TypeString, Optional: true, Default: "embed", Description: "embed (Groovy) or powerShell"},
			"groovy_script":   optional(schema.TypeString, "The Groovy script (script_type embed)"),
			"windows_script":  optional(schema.TypeString, "The PowerShell script (script_type powerShell)"),
			"linux_script":    optional(schema.TypeString, "The Linux script"),
			"windows_cmdline": optional(schema.TypeString, "The Windows command line"),
			"linux_cmdline":   optional(schema.TypeString, "The Linux command line"),
			"interval":        optComputed(schema.TypeInt, "The run interval in seconds"),
			"data_type":       optComputed(schema.TypeInt, "0 for properties, 1 for ERI (topology) output"),
			"access_group_ids": {Type: schema.TypeList, Optional: true, Computed: true, Description: "The access group ids",
				Elem: &schema.Schema{Type: schema.TypeInt}},
		},
	}
}

// propertysourceBody builds the request body from the attributes include accepts.
func propertysourceBody(d *schema.ResourceData, include func(attr string) bool) map[string]interface{} {
	body := map[string]interface{}{}
	for attr, key := range propertysourceStrings {
		if include(attr) {
			body[key] = d.Get(attr).(string)
		}
	}
	// numbers are sent whenever included, 0 too: GetOk would drop an explicit 0 (interval = 0 never reached the API)
	for attr, key := range propertysourceInts {
		if include(attr) {
			body[key] = d.Get(attr).(int)
		}
	}
	if include("access_group_ids") {
		if v, ok := d.GetOk("access_group_ids"); ok {
			body["accessGroupIds"] = v.([]interface{})
		}
	}
	return body
}

func createPropertysource(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	// on create, numbers only when written in the config, so an omitted one keeps LogicMonitor's default
	body := propertysourceBody(d, func(attr string) bool {
		if _, isInt := propertysourceInts[attr]; isInt {
			return !d.GetRawConfig().GetAttr(attr).IsNull()
		}
		return true
	})
	resp, err := m.(*client.LogicMonitorRESTAPI).PolymorphicREST(ctx, http.MethodPost, "/setting/propertyrules", body)
	if err != nil {
		return diag.Errorf("unexpected: %s", err)
	}
	id, _ := resp["id"].(float64)
	d.SetId(strconv.Itoa(int(id)))
	return readPropertysource(ctx, d, m)
}

func updatePropertysource(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	body := propertysourceBody(d, func(attr string) bool { return d.HasChange(attr) })
	if len(body) > 0 {
		_, err := m.(*client.LogicMonitorRESTAPI).PolymorphicREST(ctx, http.MethodPatch, "/setting/propertyrules/"+d.Id(), body)
		if err != nil {
			return diag.Errorf("unexpected: %s", err)
		}
	}
	return readPropertysource(ctx, d, m)
}

func readPropertysource(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	ps, err := m.(*client.LogicMonitorRESTAPI).PolymorphicREST(ctx, http.MethodGet, "/setting/propertyrules/"+d.Id(), nil)
	if err != nil {
		if utils.IsNotFoundError(err) {
			d.SetId("")
			return nil
		}
		return diag.Errorf("unexpected: %s", err)
	}
	for attr, key := range propertysourceStrings {
		s, _ := ps[key].(string)
		d.Set(attr, s)
	}
	for attr, key := range propertysourceInts {
		f, _ := ps[key].(float64)
		d.Set(attr, int(f))
	}
	ids := []int{}
	l, _ := ps["accessGroupIds"].([]interface{})
	for _, v := range l {
		f, _ := v.(float64)
		ids = append(ids, int(f))
	}
	d.Set("access_group_ids", ids)
	return nil
}

func stringNotEmpty(v interface{}, k string) ([]string, []error) {
	if v.(string) == "" {
		return nil, []error{fmt.Errorf("%s must not be empty", k)}
	}
	return nil, nil
}

func sortedTags(tags string) string {
	l := strings.Split(tags, ",")
	for i := range l {
		l[i] = strings.TrimSpace(l[i])
	}
	sort.Strings(l)
	return strings.Join(l, ",")
}
