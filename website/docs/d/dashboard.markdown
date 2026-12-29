---
layout: "logicmonitor"
page_title: "LogicMonitor: logicmonitor_dashboard"
sidebar_current: "docs-logicmonitor-datasources-dashboard"
description: |-
  Get information on a LogicMonitor dashboard resource
---

# logicmonitor_dashboard

This can be used to get information on a LogicMonitor dashboard resource given a filter value from argument list

## Example Usage    
### Dashboard
```hcl
# Datasource to get information of LogicMonitor dashboard
data "logicmonitor_Dashboard" "my_Dashboard" {
        filter = "description~\"my dashboard\""
        depends_on = [
            logicmonitor_dashboard.mydashboard
        ]
}
```

## Argument Reference

The following arguments are supported:
* `filter` - (Optional) Filters the response according to the operator and value specified.More Info: https://www.logicmonitor.com/support/adding-dashboards. Please refer the filter arguments from resources tab.

* `depends_on` - (Optional) meta-argument within data blocks defers reading of the data source until after all changes to the dependencies have been applied.


## Retrieving multiple matches

`logicmonitor_dashboards` returns every dashboard that matches `filter` (or all of them, if `filter` is omitted), instead of requiring a filter that narrows the result down to exactly one record.

```hcl
data "logicmonitor_dashboards" "all_matches" {
  filter    = "description~\"my dashboard\""
  page_size = 300
}

output "dashboard_count" {
  value = data.logicmonitor_dashboards.all_matches.total
}
```

### Argument Reference

* `filter` - (Optional) Same filter syntax as `logicmonitor_dashboard` above. Omit it to retrieve every dashboard.
* `page_size` - (Optional) Number of records requested per underlying API page while the data source transparently pages through all matches. Defaults to `300`.
* `fields` - (Optional) Attributes to return for each item, as a list of the snake_case names used in `items`, for example `["id", "name"]`. The API is asked only for these fields, `id` is always returned, and attributes that are not listed hold their zero value (`""`, `0`, or `false`) in `items`. Omit it to return the API's default field set.
* `max_response_mb` - (Optional) Largest response, in MiB, that the data source may build. Terraform limits a single provider response to 256 MB and a plural data source returns all of its items in one response, so the value must be between `1` and `256`. Defaults to `230`. The size is estimated from the first page and from a few pages spread across the result, and a read that is expected to exceed the value fails early with a message instead of failing after every page has been fetched.
* `count_only` - (Optional) When `true`, the data source makes a single API call for one item with only its `id`, returns `total`, and leaves `items` empty. It cannot be combined with `fields`, and the size checks do not apply. Defaults to `false`.

### Attribute Reference

* `total` - Total number of dashboard records matching `filter`.
* `items` - List of matching dashboard records. Each entry exposes the same read-only attributes as `logicmonitor_dashboard` above, so e.g. `data.logicmonitor_dashboards.all_matches.items[0].id` is available. Use `fields` to limit the attributes that are returned; see "Recommended fields for import" below for a ready-made list.

### Checking the size first

Terraform limits a single provider response to 256 MB, and a plural data source returns every matching record in one response. To find out how many dashboard records a `filter` matches without fetching them, set `count_only`:

```hcl
data "logicmonitor_dashboards" "size_check" {
  filter     = "description~\"my dashboard\""
  count_only = true
}

output "dashboard_matches" {
  value = data.logicmonitor_dashboards.size_check.total
}
```

`items` is empty in this mode. Use the total to decide whether to narrow the `filter` or select fewer `fields`.

### When the response is too large

The data source stops as soon as it expects the response to exceed `max_response_mb`, instead of fetching every page and then failing with a gRPC error. For example:

```
matched 40000 Dashboard records, projected response ~310 MB exceeds max_response_mb=230 (gRPC limit 256 MB). Narrow "filter", set "fields" to drop large attributes (for example custom_properties), run with count_only = true to check sizes first, or split the read into several data sources.
```

To bring the response under the limit:

* narrow `filter` so fewer records match,
* set `fields` to drop large attributes such as `custom_properties`,
* run with `count_only = true` first to see how many records match, or
* split the read into several data sources with different filters.

### Recommended fields for import

To bring existing records under Terraform management as `logicmonitor_dashboard` resources, select every attribute the resource can set. With this `fields` list, each argument can be read from `each.value`, so the imported resources plan with no changes. Arguments that the resource defines as nested blocks are mapped with `dynamic` blocks. `id` is only used as the `for_each` key and the import ID; the resource computes its own `id`. Attributes that are not selected hold their zero value in `items`, so do not map them.

The `import` block is required: without it, Terraform plans to create a new copy of every existing record instead of adopting it. `for_each` in an `import` block needs Terraform 1.7 or later. Before applying, check that the plan reports the records as `to import` and shows `0 to add`.

```hcl
data "logicmonitor_dashboards" "import_source" {
  filter = "description~\"my dashboard\""
  fields = [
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
  ]
}

locals {
  dashboards_by_id = {
    for item in data.logicmonitor_dashboards.import_source.items :
    tostring(item.id) => item
  }
}

resource "logicmonitor_dashboard" "imported" {
  for_each = local.dashboards_by_id

  description    = each.value.description
  group_id       = each.value.group_id
  group_name     = each.value.group_name
  name           = each.value.name
  owner          = each.value.owner
  sharable       = each.value.sharable
  template       = each.value.template
  widget_tokens  = each.value.widget_tokens
  widgets_config = each.value.widgets_config
}

import {
  for_each = local.dashboards_by_id

  to = logicmonitor_dashboard.imported[each.key]
  id = each.key
}
```