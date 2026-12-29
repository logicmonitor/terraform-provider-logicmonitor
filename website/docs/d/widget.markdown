---
layout: "logicmonitor"
page_title: "LogicMonitor: logicmonitor_widget"
sidebar_current: "docs-logicmonitor-datasources-widget"
description: |-
  Get information on a LogicMonitor widget resource
---

# logicmonitor_widget

This can be used to get information on a LogicMonitor widget resource given a filter value from argument list

## Example Usage    
### Widget
```hcl
# Datasource to get information of LogicMonitor widget
data "logicmonitor_Widget" "my_Widget" {
        filter = "name~\"Memory - log-ingest:pods\""
        depends_on = [
            logicmonitor_widget.custom_graph
        ]
}
```

## Argument Reference

The following arguments are supported:
* `filter` - (Optional) Filters the response according to the operator and value specified. More Info: https://www.logicmonitor.com/support/widgets-overview. Please refer the filter arguments from resources tab. Supported widget types include `cgraph`, `bigNumber`, and `pieChart`.

* `depends_on` - (Optional) meta-argument within data blocks defers reading of the data source until after all changes to the dependencies have been applied.


## Retrieving multiple matches

`logicmonitor_widgets` returns every widget that matches `filter` (or all of them, if `filter` is omitted), instead of requiring a filter that narrows the result down to exactly one record.

```hcl
data "logicmonitor_widgets" "all_matches" {
  filter    = "name~\"Memory - log-ingest:pods\""
  page_size = 300
}

output "widget_count" {
  value = data.logicmonitor_widgets.all_matches.total
}
```

### Argument Reference

* `filter` - (Optional) Same filter syntax as `logicmonitor_widget` above. Omit it to retrieve every widget.
* `page_size` - (Optional) Number of records requested per underlying API page while the data source transparently pages through all matches. Defaults to `300`.
* `fields` - (Optional) Attributes to return for each item, as a list of the snake_case names used in `items`, for example `["id", "name"]`. The API is asked only for these fields, `id` is always returned, and attributes that are not listed hold their zero value (`""`, `0`, or `false`) in `items`. Omit it to return the API's default field set.
* `max_response_mb` - (Optional) Largest response, in MiB, that the data source may build. Terraform limits a single provider response to 256 MB and a plural data source returns all of its items in one response, so the value must be between `1` and `256`. Defaults to `230`. The size is estimated from the first page and from a few pages spread across the result, and a read that is expected to exceed the value fails early with a message instead of failing after every page has been fetched.
* `count_only` - (Optional) When `true`, the data source makes a single API call for one item with only its `id`, returns `total`, and leaves `items` empty. It cannot be combined with `fields`, and the size checks do not apply. Defaults to `false`.

### Attribute Reference

* `total` - Total number of widget records matching `filter`.
* `items` - List of matching widget records. Each entry exposes the same read-only attributes as `logicmonitor_widget` above, so e.g. `data.logicmonitor_widgets.all_matches.items[0].id` is available. Use `fields` to limit the attributes that are returned; see "Recommended fields for import" below for a ready-made list.

### Checking the size first

Terraform limits a single provider response to 256 MB, and a plural data source returns every matching record in one response. To find out how many widget records a `filter` matches without fetching them, set `count_only`:

```hcl
data "logicmonitor_widgets" "size_check" {
  filter     = "name~\"Memory - log-ingest:pods\""
  count_only = true
}

output "widget_matches" {
  value = data.logicmonitor_widgets.size_check.total
}
```

`items` is empty in this mode. Use the total to decide whether to narrow the `filter` or select fewer `fields`.

### When the response is too large

The data source stops as soon as it expects the response to exceed `max_response_mb`, instead of fetching every page and then failing with a gRPC error. For example:

```
matched 40000 Widget records, projected response ~310 MB exceeds max_response_mb=230 (gRPC limit 256 MB). Narrow "filter", set "fields" to drop large attributes (for example custom_properties), run with count_only = true to check sizes first, or split the read into several data sources.
```

To bring the response under the limit:

* narrow `filter` so fewer records match,
* set `fields` to drop large attributes such as `custom_properties`,
* run with `count_only = true` first to see how many records match, or
* split the read into several data sources with different filters.

### Recommended fields for import

To bring existing records under Terraform management as `logicmonitor_widget` resources, select every attribute the resource can set. With this `fields` list, each argument can be read from `each.value`, so the imported resources plan with no changes. Arguments that the resource defines as nested blocks are mapped with `dynamic` blocks. `id` is only used as the `for_each` key and the import ID; the resource computes its own `id`. Attributes that are not selected hold their zero value in `items`, so do not map them.

The `import` block is required: without it, Terraform plans to create a new copy of every existing record instead of adopting it. `for_each` in an `import` block needs Terraform 1.7 or later. Before applying, check that the plan reports the records as `to import` and shows `0 to add`.

```hcl
data "logicmonitor_widgets" "import_source" {
  filter = "name~\"Memory - log-ingest:pods\""
  fields = [
    "id",
    "dashboard_id",
    "description",
    "interval",
    "name",
    "support_key_word",
    "theme",
    "timescale",
    "type",
    "graph_info",
    "big_number_info",
    "pie_chart_info",
    "alert_info",
    "noc_info",
    "table_info",
    "text_info",
  ]
}

locals {
  widgets_by_id = {
    for item in data.logicmonitor_widgets.import_source.items :
    tostring(item.id) => item
  }
}

resource "logicmonitor_widget" "imported" {
  for_each = local.widgets_by_id

  dashboard_id     = each.value.dashboard_id
  description      = each.value.description
  interval         = each.value.interval
  name             = each.value.name
  support_key_word = each.value.support_key_word
  theme            = each.value.theme
  timescale        = each.value.timescale
  type             = each.value.type

  dynamic "graph_info" {
    for_each = each.value.graph_info
    content {
      aggregate                   = graph_info.value.aggregate
      desc                        = graph_info.value.desc
      global_consolidate_function = graph_info.value.global_consolidate_function
      id                          = graph_info.value.id
      max_value                   = graph_info.value.max_value
      min_value                   = graph_info.value.min_value
      scale_unit                  = graph_info.value.scale_unit
      top_x                       = graph_info.value.top_x
      vertical_label              = graph_info.value.vertical_label

      dynamic "data_points" {
        for_each = graph_info.value.data_points
        content {
          aggregate_function     = data_points.value.aggregate_function
          consolidate_function   = data_points.value.consolidate_function
          data_point_id          = data_points.value.data_point_id
          data_point_name        = data_points.value.data_point_name
          data_source_full_name  = data_points.value.data_source_full_name
          data_source_id         = data_points.value.data_source_id
          device_display_name    = data_points.value.device_display_name
          device_group_full_path = data_points.value.device_group_full_path
          display                = data_points.value.display
          instance_name          = data_points.value.instance_name
          is_valid_exp           = data_points.value.is_valid_exp
          is_virtual_datapoint   = data_points.value.is_virtual_datapoint
          name                   = data_points.value.name
        }
      }

      dynamic "virtual_data_points" {
        for_each = graph_info.value.virtual_data_points
        content {
          custom_graph_id = virtual_data_points.value.custom_graph_id
          display         = virtual_data_points.value.display
          id              = virtual_data_points.value.id
          name            = virtual_data_points.value.name
          rpn             = virtual_data_points.value.rpn
        }
      }
    }
  }

  dynamic "big_number_info" {
    for_each = each.value.big_number_info
    content {

      dynamic "big_number_items" {
        for_each = big_number_info.value.big_number_items
        content {
          bottom_label                  = big_number_items.value.bottom_label
          change_threshold_color_toggle = big_number_items.value.change_threshold_color_toggle
          data_point_name               = big_number_items.value.data_point_name
          position                      = big_number_items.value.position
          right_label                   = big_number_items.value.right_label
          rounding                      = big_number_items.value.rounding
          use_comma_separators          = big_number_items.value.use_comma_separators

          dynamic "color_thresholds" {
            for_each = big_number_items.value.color_thresholds
            content {
              level     = color_thresholds.value.level
              relation  = color_thresholds.value.relation
              threshold = color_thresholds.value.threshold
            }
          }
        }
      }

      dynamic "counters" {
        for_each = big_number_info.value.counters
        content {
          applies_to = counters.value.applies_to
          name       = counters.value.name
        }
      }

      dynamic "data_points" {
        for_each = big_number_info.value.data_points
        content {
          aggregate_function     = data_points.value.aggregate_function
          data_point_id          = data_points.value.data_point_id
          data_point_name        = data_points.value.data_point_name
          data_source_full_name  = data_points.value.data_source_full_name
          data_source_id         = data_points.value.data_source_id
          device_display_name    = data_points.value.device_display_name
          device_group_full_path = data_points.value.device_group_full_path
          instance_name          = data_points.value.instance_name
          name                   = data_points.value.name
          type                   = data_points.value.type
        }
      }

      dynamic "virtual_data_points" {
        for_each = big_number_info.value.virtual_data_points
        content {
          name = virtual_data_points.value.name
          rpn  = virtual_data_points.value.rpn
        }
      }
    }
  }

  dynamic "pie_chart_info" {
    for_each = each.value.pie_chart_info
    content {
      group_remaining_as_others   = pie_chart_info.value.group_remaining_as_others
      hide_zero_percent_slices    = pie_chart_info.value.hide_zero_percent_slices
      max_slices_can_be_shown     = pie_chart_info.value.max_slices_can_be_shown
      show_labels_and_lines_on_pc = pie_chart_info.value.show_labels_and_lines_on_pc
      title                       = pie_chart_info.value.title

      dynamic "counters" {
        for_each = pie_chart_info.value.counters
        content {
          applies_to = counters.value.applies_to
          name       = counters.value.name
        }
      }

      dynamic "data_points" {
        for_each = pie_chart_info.value.data_points
        content {
          aggregate              = data_points.value.aggregate
          aggregate_function     = data_points.value.aggregate_function
          data_point_id          = data_points.value.data_point_id
          data_point_name        = data_points.value.data_point_name
          data_source_full_name  = data_points.value.data_source_full_name
          data_source_id         = data_points.value.data_source_id
          device_display_name    = data_points.value.device_display_name
          device_group_full_path = data_points.value.device_group_full_path
          glob_mode              = data_points.value.glob_mode
          instance_name          = data_points.value.instance_name
          name                   = data_points.value.name
          top10                  = data_points.value.top10
          type                   = data_points.value.type
        }
      }

      dynamic "pie_chart_items" {
        for_each = pie_chart_info.value.pie_chart_items
        content {
          color           = pie_chart_items.value.color
          data_point_name = pie_chart_items.value.data_point_name
          legend          = pie_chart_items.value.legend
        }
      }

      dynamic "virtual_data_points" {
        for_each = pie_chart_info.value.virtual_data_points
        content {
          name = virtual_data_points.value.name
          rpn  = virtual_data_points.value.rpn
        }
      }
    }
  }

  dynamic "alert_info" {
    for_each = each.value.alert_info
    content {
      clone_widget_id            = alert_info.value.clone_widget_id
      display_settings           = alert_info.value.display_settings
      filters                    = alert_info.value.filters
      is_support_custom_property = alert_info.value.is_support_custom_property
      parsed_filters             = alert_info.value.parsed_filters
      refresh_frequency          = alert_info.value.refresh_frequency
      support_custom_property    = alert_info.value.support_custom_property
      widget_color_schema        = alert_info.value.widget_color_schema
    }
  }

  dynamic "noc_info" {
    for_each = each.value.noc_info
    content {
      ack_checked                = noc_info.value.ack_checked
      clone_widget_id            = noc_info.value.clone_widget_id
      display_column             = noc_info.value.display_column
      display_critical_alert     = noc_info.value.display_critical_alert
      display_error_alert        = noc_info.value.display_error_alert
      display_settings           = noc_info.value.display_settings
      display_warn_alert         = noc_info.value.display_warn_alert
      is_support_custom_property = noc_info.value.is_support_custom_property
      sdt_checked                = noc_info.value.sdt_checked
      sort_by                    = noc_info.value.sort_by
      support_custom_property    = noc_info.value.support_custom_property
      widget_filters             = noc_info.value.widget_filters

      dynamic "items" {
        for_each = noc_info.value.items
        content {
          data_point_name          = items.value.data_point_name
          data_source_display_name = items.value.data_source_display_name
          device_display_name      = items.value.device_display_name
          device_group_full_path   = items.value.device_group_full_path
          group_by                 = items.value.group_by
          instance_name            = items.value.instance_name
          name                     = items.value.name
          noc_item_options         = items.value.noc_item_options
          type                     = items.value.type
          website_group_name       = items.value.website_group_name
          website_name             = items.value.website_name
        }
      }
    }
  }

  dynamic "table_info" {
    for_each = each.value.table_info
    content {
      clone_widget_id            = table_info.value.clone_widget_id
      display_settings           = table_info.value.display_settings
      forecast                   = table_info.value.forecast
      is_support_custom_property = table_info.value.is_support_custom_property
      support_custom_property    = table_info.value.support_custom_property
      widget_filters             = table_info.value.widget_filters

      dynamic "columns" {
        for_each = table_info.value.columns
        content {
          column_name        = columns.value.column_name
          data_point         = columns.value.data_point
          enable_forecast    = columns.value.enable_forecast
          id                 = columns.value.id
          index              = columns.value.index
          position           = columns.value.position
          properties_options = columns.value.properties_options
          rounding_decimal   = columns.value.rounding_decimal
          rpn                = columns.value.rpn
          unit_label         = columns.value.unit_label

          dynamic "alternate_data_points" {
            for_each = columns.value.alternate_data_points
            content {
              data_point_id         = alternate_data_points.value.data_point_id
              data_point_name       = alternate_data_points.value.data_point_name
              data_source_full_name = alternate_data_points.value.data_source_full_name
              data_source_id        = alternate_data_points.value.data_source_id
              is_multiple           = alternate_data_points.value.is_multiple
            }
          }
        }
      }

      dynamic "rows" {
        for_each = table_info.value.rows
        content {
          device_display_name = rows.value.device_display_name
          device_id           = rows.value.device_id
          group_full_path     = rows.value.group_full_path
          group_id            = rows.value.group_id
          id                  = rows.value.id
          label               = rows.value.label
          position            = rows.value.position

          dynamic "instances" {
            for_each = rows.value.instances
            content {
              data_point_id          = instances.value.data_point_id
              data_point_name        = instances.value.data_point_name
              instance_id            = instances.value.instance_id
              instance_name          = instances.value.instance_name
              validation_status_code = instances.value.validation_status_code
            }
          }
        }
      }
    }
  }

  dynamic "text_info" {
    for_each = each.value.text_info
    content {
      clone_widget_id            = text_info.value.clone_widget_id
      content                    = text_info.value.content
      display_settings           = text_info.value.display_settings
      is_support_custom_property = text_info.value.is_support_custom_property
      support_custom_property    = text_info.value.support_custom_property
    }
  }
}

import {
  for_each = local.widgets_by_id

  to = logicmonitor_widget.imported[each.key]
  id = each.key
}
```