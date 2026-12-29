---
layout: "logicmonitor"
page_title: "LogicMonitor: logicmonitor_device"
sidebar_current: "docs-logicmonitor-datasources-device"
description: |-
  Get information on a LogicMonitor device resource
---

# logicmonitor_device

This can be used to get information on a LogicMonitor device resource given a filter value from argument list

## Example Usage    
### Device
```hcl
# Datasource to get information of LogicMonitor device
data "logicmonitor_Device" "my_Device" {
        filter = "displayName~\"Cisco Router Test\""
        depends_on = [
            logicmonitor_device.my_device
        ]
}
```

## Argument Reference

The following arguments are supported:
* `filter` - (Optional) Filters the response according to the operator and value specified.More Info: https://www.logicmonitor.com/support/rest-api-developers-guide/v1/devices/about-the-device-resource. Please refer the filter arguments from resources tab.

* `depends_on` - (Optional) meta-argument within data blocks defers reading of the data source until after all changes to the dependencies have been applied.


## Retrieving multiple matches

`logicmonitor_devices` returns every device that matches `filter` (or all of them, if `filter` is omitted), instead of requiring a filter that narrows the result down to exactly one record.

```hcl
data "logicmonitor_devices" "all_matches" {
  filter    = "displayName~\"Cisco Router Test\""
  page_size = 300
}

output "device_count" {
  value = data.logicmonitor_devices.all_matches.total
}
```

### Argument Reference

* `filter` - (Optional) Same filter syntax as `logicmonitor_device` above. Omit it to retrieve every device.
* `page_size` - (Optional) Number of records requested per underlying API page while the data source transparently pages through all matches. Defaults to `300`.
* `fields` - (Optional) Attributes to return for each item, as a list of the snake_case names used in `items`, for example `["id", "name"]`. The API is asked only for these fields, `id` is always returned, and attributes that are not listed hold their zero value (`""`, `0`, or `false`) in `items`. Omit it to return the API's default field set.
* `max_response_mb` - (Optional) Largest response, in MiB, that the data source may build. Terraform limits a single provider response to 256 MB and a plural data source returns all of its items in one response, so the value must be between `1` and `256`. Defaults to `230`. The size is estimated from the first page and from a few pages spread across the result, and a read that is expected to exceed the value fails early with a message instead of failing after every page has been fetched.
* `count_only` - (Optional) When `true`, the data source makes a single API call for one item with only its `id`, returns `total`, and leaves `items` empty. It cannot be combined with `fields`, and the size checks do not apply. Defaults to `false`.

### Attribute Reference

* `total` - Total number of device records matching `filter`.
* `items` - List of matching device records. Each entry exposes the same read-only attributes as `logicmonitor_device` above, so e.g. `data.logicmonitor_devices.all_matches.items[0].id` is available. Use `fields` to limit the attributes that are returned; see "Recommended fields for import" below for a ready-made list.

### Checking the size first

Terraform limits a single provider response to 256 MB, and a plural data source returns every matching record in one response. To find out how many device records a `filter` matches without fetching them, set `count_only`:

```hcl
data "logicmonitor_devices" "size_check" {
  filter     = "displayName~\"Cisco Router Test\""
  count_only = true
}

output "device_matches" {
  value = data.logicmonitor_devices.size_check.total
}
```

`items` is empty in this mode. Use the total to decide whether to narrow the `filter` or select fewer `fields`.

### When the response is too large

The data source stops as soon as it expects the response to exceed `max_response_mb`, instead of fetching every page and then failing with a gRPC error. For example:

```
matched 40000 Device records, projected response ~310 MB exceeds max_response_mb=230 (gRPC limit 256 MB). Narrow "filter", set "fields" to drop large attributes (for example custom_properties), run with count_only = true to check sizes first, or split the read into several data sources.
```

To bring the response under the limit:

* narrow `filter` so fewer records match,
* set `fields` to drop large attributes such as `custom_properties`,
* run with `count_only = true` first to see how many records match, or
* split the read into several data sources with different filters.

### Recommended fields for import

To bring existing records under Terraform management as `logicmonitor_device` resources, select every attribute the resource can set. With this `fields` list, each argument can be read from `each.value`, so the imported resources plan with no changes. Arguments that the resource defines as nested blocks are mapped with `dynamic` blocks. `id` is only used as the `for_each` key and the import ID; the resource computes its own `id`. Attributes that are not selected hold their zero value in `items`, so do not map them.

The `import` block is required: without it, Terraform plans to create a new copy of every existing record instead of adopting it. `for_each` in an `import` block needs Terraform 1.7 or later. Before applying, check that the plan reports the records as `to import` and shows `0 to add`.

```hcl
data "logicmonitor_devices" "import_source" {
  filter = "displayName~\"Cisco Router Test\""
  fields = [
    "alert_expr",
    "auto_balanced_collector_group_id",
    "checkpoints",
    "contains_multi_value",
    "current_collector_id",
    "current_log_collector_id",
    "custom_properties",
    "description",
    "device_type",
    "disable_alerting",
    "display_name",
    "domain",
    "enable_netflow",
    "global_sm_alert_cond",
    "group_ids",
    "host",
    "host_group_ids",
    "id",
    "ignore_s_s_l",
    "individual_alert_level",
    "individual_sm_alert_enable",
    "is_internal",
    "is_preferred_log_collector_configured",
    "link",
    "log_collector_id",
    "name",
    "need_stc_grp_and_sorted_c_p",
    "netflow_collector_id",
    "op",
    "overall_alert_level",
    "page_load_alert_time_in_m_s",
    "percent_pkts_not_receive_in_time",
    "polling_interval",
    "preferred_collector_id",
    "related_device_id",
    "resource_ids",
    "schema",
    "steps",
    "stop_monitoring",
    "synthetics_collector_ids",
    "template",
    "test_location",
    "timeout_in_m_s_pkts_not_receive",
    "transition",
    "trigger_s_s_l_expiration_alert",
    "trigger_s_s_l_status_alert",
    "type",
    "use_default_alert_setting",
    "use_default_location_setting",
  ]
}

locals {
  devices_by_id = {
    for item in data.logicmonitor_devices.import_source.items :
    tostring(item.id) => item
  }
}

resource "logicmonitor_device" "imported" {
  for_each = local.devices_by_id

  alert_expr                            = each.value.alert_expr
  auto_balanced_collector_group_id      = each.value.auto_balanced_collector_group_id
  checkpoints                           = each.value.checkpoints
  contains_multi_value                  = each.value.contains_multi_value
  current_collector_id                  = each.value.current_collector_id
  current_log_collector_id              = each.value.current_log_collector_id
  custom_properties                     = each.value.custom_properties
  description                           = each.value.description
  device_type                           = each.value.device_type
  disable_alerting                      = each.value.disable_alerting
  display_name                          = each.value.display_name
  domain                                = each.value.domain
  enable_netflow                        = each.value.enable_netflow
  global_sm_alert_cond                  = each.value.global_sm_alert_cond
  group_ids                             = each.value.group_ids
  host                                  = each.value.host
  host_group_ids                        = each.value.host_group_ids
  ignore_s_s_l                          = each.value.ignore_s_s_l
  individual_alert_level                = each.value.individual_alert_level
  individual_sm_alert_enable            = each.value.individual_sm_alert_enable
  is_internal                           = each.value.is_internal
  is_preferred_log_collector_configured = each.value.is_preferred_log_collector_configured
  link                                  = each.value.link
  log_collector_id                      = each.value.log_collector_id
  name                                  = each.value.name
  need_stc_grp_and_sorted_c_p           = each.value.need_stc_grp_and_sorted_c_p
  netflow_collector_id                  = each.value.netflow_collector_id
  op                                    = each.value.op
  overall_alert_level                   = each.value.overall_alert_level
  page_load_alert_time_in_m_s           = each.value.page_load_alert_time_in_m_s
  percent_pkts_not_receive_in_time      = each.value.percent_pkts_not_receive_in_time
  polling_interval                      = each.value.polling_interval
  preferred_collector_id                = each.value.preferred_collector_id
  related_device_id                     = each.value.related_device_id
  resource_ids                          = each.value.resource_ids
  schema                                = each.value.schema
  steps                                 = each.value.steps
  stop_monitoring                       = each.value.stop_monitoring
  synthetics_collector_ids              = each.value.synthetics_collector_ids
  test_location                         = each.value.test_location
  timeout_in_m_s_pkts_not_receive       = each.value.timeout_in_m_s_pkts_not_receive
  transition                            = each.value.transition
  trigger_s_s_l_expiration_alert        = each.value.trigger_s_s_l_expiration_alert
  trigger_s_s_l_status_alert            = each.value.trigger_s_s_l_status_alert
  type                                  = each.value.type
  use_default_alert_setting             = each.value.use_default_alert_setting
  use_default_location_setting          = each.value.use_default_location_setting

  dynamic "template" {
    for_each = each.value.template
    content {
      empty = template.value.empty
    }
  }
}

import {
  for_each = local.devices_by_id

  to = logicmonitor_device.imported[each.key]
  id = each.key
}
```