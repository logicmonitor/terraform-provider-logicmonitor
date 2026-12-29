package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"terraform-provider-logicmonitor/client"
	"terraform-provider-logicmonitor/client/collector"
	"terraform-provider-logicmonitor/models"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// convert string ID to floating point number
func IsID(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

// SuppressSensitiveIfRedactedOrEmpty prevents perpetual drift when APIs return
// redacted or empty values for secret fields during refresh.
func SuppressSensitiveIfRedactedOrEmpty(_ string, oldValue, newValue string, _ *schema.ResourceData) bool {
	// Keep create-time diffs visible when there is no prior state.
	if oldValue == "" && strings.TrimSpace(newValue) != "" {
		return false
	}

	oldMaskedOrEmpty := isSensitiveMaskedOrEmpty(oldValue)
	newMaskedOrEmpty := isSensitiveMaskedOrEmpty(newValue)

	// Suppress when either side is masked/empty because API refresh may redact secrets.
	if oldMaskedOrEmpty || newMaskedOrEmpty {
		return true
	}

	return false
}

func isSensitiveMaskedOrEmpty(value string) bool {
	normalized := strings.TrimSpace(strings.ToLower(value))
	if normalized == "" {
		return true
	}

	if strings.Contains(normalized, "redacted") || strings.Contains(normalized, "masked") {
		return true
	}

	allMaskChars := true
	for _, r := range normalized {
		if r != '*' && r != 'x' && r != 'X' && r != '-' {
			allMaskChars = false
			break
		}
	}
	if allMaskChars {
		return true
	}

	return false
}

// retrieve installer url
func SetInstallerUrl(d *schema.ResourceData, m *models.Collector, client *client.LogicMonitorRESTAPI) diag.Diagnostics {
	var diags diag.Diagnostics

	params := collector.NewMiscGetCollectorDownloadTokenParams().WithID(m.ID)
	resp, err := client.Collector.MiscGetCollectorDownloadToken(params)
	if err != nil {
		diags = append(diags, diag.Errorf("Failed to retrieve colelctor download token: %s", err)...)
		return diags
	}

	respMap, mapOK := resp.GetPayload().(map[string]interface{})
	if !mapOK {
		diags = append(diags, diag.Errorf("unexpected collector download token response type %T", resp.GetPayload())...)
		return diags
	}
	token, tokenRetrieved := respMap["token"].(string)
	if !tokenRetrieved {
		diags = append(diags, diag.Errorf("unexpected: collector download token missing from response")...)
		return diags
	}

	company := strings.ToLower(strings.TrimSpace(os.Getenv("LM_COMPANY")))
	if company == "" {
		company = strings.ToLower(strings.TrimSpace(ResourceValue[string](d, "company")))
		if company == "" {
			diags = append(diags, diag.Errorf("No 'company' field provided")...)
		}
	}

	arch := strings.ToLower(strings.TrimSpace(ResourceValue[string](d, "arch")))
	if arch != "linux" && arch != "linux32" && arch != "linux64" && arch != "win32" && arch != "win64" {
		diags = append(diags, diag.Errorf("'arch' must be formated as 'win' or 'linux' followed by '32' or '64' bit (e.g. 'linux64')")...)
	}

	url := fmt.Sprintf("https://%s.logicmonitor.com/santaba/rest/setting/collector/collectors/%d/bootstraps/%s?token=%s&useEA=%t&monitorOthers=%t&v=3",
		company, m.ID, arch, token, ResourceValue[bool](d, "ea"), ResourceValue[bool](d, "monitor_others"))

	collectorSize := strings.ToLower(strings.TrimSpace(ResourceValue[string](d, "collector_size")))
	if collectorSize != "nano" && collectorSize != "small" && collectorSize != "medium" && collectorSize != "large" {
		diags = append(diags, diag.Errorf("'collector_size' must be one of nano, small, medium, or large")...)
	} else {
		url = url + "&collectorSize=" + collectorSize
	}

	collectorVersion := strings.ReplaceAll(strings.TrimSpace(ResourceValue[string](d, "build")), ".", "")
	if collectorVersion != "" {
		url = url + "&collectorVersion=" + collectorVersion
	}

	if diags != nil {
		return diags
	}

	var urlMap map[string]string
	if arch == "win32" || arch == "win64" {
		urlMap = map[string]string{
			"URL": url,
		}
	} else {
		urlMap = map[string]string{
			"URL":      url,
			"cURL cmd": fmt.Sprintf("curl -o LogicmonitorBootstrap64_%d.bin '%s'", m.ID, url),
			"Wget cmd": fmt.Sprintf("wget -O LogicmonitorBootstrap64_%d.bin '%s'", m.ID, url),
		}
	}

	m.InstallerURLCmds = urlMap
	log.Printf("installer URL map: %v", m.InstallerURLCmds)
	return nil
}

// retrieve resource custom properties from map structure
func GetPropertiesFromMap(d map[string]interface{}, key string) (t []*models.NameAndValue) {
	if r, ok := d[key]; ok {
		return getPropertiesFromInterface(r)
	}
	return
}

// retrieve resource custom properties from resource structure
func GetPropertiesFromResource(d *schema.ResourceData, key string) (t []*models.NameAndValue) {
	r := d.Get(key)
	return getPropertiesFromInterface(r)
}

// getStringOrEmpty returns the string at key.
// A missing key yields "". A value of the wrong type yields "" and a [WARN] log.
func getStringOrEmpty(m map[string]interface{}, key string) string {
	v, ok := mapValue(m, key)
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		log.Printf("[WARN] expected string for %q, got %T", key, v)
		return ""
	}
	return s
}

// getStringPtr returns a pointer to the string at key when the key is present.
// A missing key yields nil so omitempty fields stay omitted. A type mismatch logs [WARN] and yields nil.
func getStringPtr(m map[string]interface{}, key string) *string {
	v, ok := mapValue(m, key)
	if !ok {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		log.Printf("[WARN] expected string for %q, got %T", key, v)
		return nil
	}
	return &s
}

// getBoolOrFalse returns the bool at key.
// A missing key yields false. A value of the wrong type yields false and a [WARN] log.
func getBoolOrFalse(m map[string]interface{}, key string) bool {
	v, ok := mapValue(m, key)
	if !ok {
		return false
	}
	b, ok := v.(bool)
	if !ok {
		log.Printf("[WARN] expected bool for %q, got %T", key, v)
		return false
	}
	return b
}

// getInt32OrZero returns the integer at key as int32.
// It accepts int, int32, int64 and float64. A missing key yields 0. A mismatch logs [WARN] and yields 0.
func getInt32OrZero(m map[string]interface{}, key string) int32 {
	v, ok := mapValue(m, key)
	if !ok {
		return 0
	}
	n, ok := asInt32(v)
	if !ok {
		log.Printf("[WARN] expected integer for %q, got %T", key, v)
		return 0
	}
	return n
}

// getInt32Ptr returns a pointer to the integer at key when the key is present.
func getInt32Ptr(m map[string]interface{}, key string) *int32 {
	v, ok := mapValue(m, key)
	if !ok {
		return nil
	}
	n, ok := asInt32(v)
	if !ok {
		log.Printf("[WARN] expected integer for %q, got %T", key, v)
		return nil
	}
	return &n
}

// getFloat64OrZero returns the float64 at key.
// A missing key yields 0. A mismatch logs [WARN] and yields 0.
func getFloat64OrZero(m map[string]interface{}, key string) float64 {
	v, ok := mapValue(m, key)
	if !ok {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int32:
		return float64(n)
	case int64:
		return float64(n)
	default:
		log.Printf("[WARN] expected float for %q, got %T", key, v)
		return 0
	}
}

// mapValue returns the value at key when it is present and non-nil.
func mapValue(m map[string]interface{}, key string) (interface{}, bool) {
	if m == nil {
		return nil, false
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil, false
	}
	return v, true
}

func asInt32(v interface{}) (int32, bool) {
	switch n := v.(type) {
	case int:
		return int32(n), true
	case int32:
		return n, true
	case int64:
		return int32(n), true
	case float64:
		return int32(n), true
	default:
		return 0, false
	}
}

// getInterfaceSlice accepts a nil value, a []interface{} or a *schema.Set.
// Any other type logs [WARN] and yields nil.
func getInterfaceSlice(v interface{}) []interface{} {
	switch t := v.(type) {
	case nil:
		return nil
	case []interface{}:
		return t
	case *schema.Set:
		if t == nil {
			return nil
		}
		return t.List()
	default:
		log.Printf("[WARN] expected list, got %T", v)
		return nil
	}
}

// getMap returns v when it is a map[string]interface{}.
// A non-nil value of another type logs [WARN].
func getMap(v interface{}) (map[string]interface{}, bool) {
	if v == nil {
		return nil, false
	}
	m, ok := v.(map[string]interface{})
	if !ok {
		log.Printf("[WARN] expected map, got %T", v)
		return nil, false
	}
	return m, true
}

// getInt32Slice converts []interface{}, *schema.Set, []int or []int32 into []int32.
// Element type mismatches are logged and skipped.
func getInt32Slice(v interface{}) []int32 {
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case []int32:
		return t
	case []int:
		out := make([]int32, len(t))
		for i, n := range t {
			out[i] = int32(n)
		}
		return out
	}
	// getInterfaceSlice already accepts []interface{} and *schema.Set, and logs
	// any other type. A nil list has nothing to convert.
	list := getInterfaceSlice(v)
	if list == nil {
		return nil
	}
	out := make([]int32, 0, len(list))
	for _, item := range list {
		n, ok := asInt32(item)
		if !ok {
			log.Printf("[WARN] expected integer list element, got %T", item)
			continue
		}
		out = append(out, n)
	}
	return out
}

// StringFromMap is the exported form of getStringOrEmpty for generated Model functions.
func StringFromMap(m map[string]interface{}, key string) string {
	return getStringOrEmpty(m, key)
}

// BoolFromMap is the exported form of getBoolOrFalse for generated Model functions.
func BoolFromMap(m map[string]interface{}, key string) bool {
	return getBoolOrFalse(m, key)
}

// IntFromMap returns the integer at key as an int for generated Model functions.
func IntFromMap(m map[string]interface{}, key string) int {
	return int(getInt32OrZero(m, key))
}

// ParseIntOrZero parses s as an int for a resource id stored as a string.
// An empty string is an unset id on create and yields 0. Any other parse
// error is logged and yields 0, so a bad id is reported instead of discarded.
func ParseIntOrZero(s string) int {
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		log.Printf("[WARN] expected integer, got %q: %v", s, err)
		return 0
	}
	return n
}

// Float64FromMap returns the float64 at key for generated Model functions.
func Float64FromMap(m map[string]interface{}, key string) float64 {
	return getFloat64OrZero(m, key)
}

// Float32FromMap returns the float32 at key for generated Model functions.
func Float32FromMap(m map[string]interface{}, key string) float32 {
	return float32(getFloat64OrZero(m, key))
}

// InterfaceSliceFromValue is the exported form of getInterfaceSlice.
func InterfaceSliceFromValue(v interface{}) []interface{} {
	return getInterfaceSlice(v)
}

// MapFromValue returns v as a map. A mismatch logs [WARN] and yields an empty map.
func MapFromValue(v interface{}) map[string]interface{} {
	m, ok := getMap(v)
	if !ok || m == nil {
		return map[string]interface{}{}
	}
	return m
}

// StringSliceFromValue converts a *schema.Set, []string or []interface{} into []string.
func StringSliceFromValue(v interface{}) []string {
	if v == nil {
		return nil
	}
	if s, ok := v.([]string); ok {
		return s
	}
	list := getInterfaceSlice(v)
	out := make([]string, 0, len(list))
	for _, item := range list {
		s, ok := item.(string)
		if !ok {
			log.Printf("[WARN] expected string list element, got %T", item)
			continue
		}
		out = append(out, s)
	}
	return out
}

// TypedSlice returns v when it already has type []T.
// A mismatch logs [WARN] and yields nil.
func TypedSlice[T any](v interface{}) []T {
	if v == nil {
		return nil
	}
	s, ok := v.([]T)
	if !ok {
		var zero []T
		log.Printf("[WARN] expected %T, got %T", zero, v)
		return nil
	}
	return s
}

// ValueAs returns v as T. It is used by generated resource handlers for values read
// with d.GetOk. A nil or wrong-typed value logs [WARN] and yields the zero value of T,
// so a type mismatch is reported instead of panicking.
func ValueAs[T any](v interface{}) T {
	var zero T
	t, ok := v.(T)
	if !ok {
		if v != nil {
			log.Printf("[WARN] expected %T, got %T", zero, v)
		}
		return zero
	}
	return t
}

// ResourceValue returns the value stored under key in d as T. A missing key yields
// the zero value of T. A value of another type logs [WARN] and also yields the zero
// value, so generated Model(d) functions never panic on a type mismatch.
func ResourceValue[T any](d *schema.ResourceData, key string) T {
	var zero T
	if d == nil {
		return zero
	}
	raw := d.Get(key)
	v, ok := raw.(T)
	if !ok {
		if raw != nil {
			log.Printf("[WARN] expected %T for %q, got %T", zero, key, raw)
		}
		return zero
	}
	return v
}

// TypedElems returns the elements of items that have type T. Elements of another
// type are skipped and logged with [WARN]. It never panics.
func TypedElems[T any](items []interface{}) []T {
	out := make([]T, 0, len(items))
	for _, item := range items {
		v, ok := item.(T)
		if !ok {
			if item != nil {
				log.Printf("[WARN] skipping list element of unexpected type %T", item)
			}
			continue
		}
		out = append(out, v)
	}
	return out
}

// TypedPtr returns v when it already has type *T.
// A mismatch logs [WARN] and yields nil.
func TypedPtr[T any](v interface{}) *T {
	if v == nil {
		return nil
	}
	p, ok := v.(*T)
	if !ok {
		var zero T
		log.Printf("[WARN] expected *%T, got %T", zero, v)
		return nil
	}
	return p
}

func getPropertiesFromInterface(r interface{}) (t []*models.NameAndValue) {
	// Initialize empty slice to ensure we return [] instead of nil
	t = make([]*models.NameAndValue, 0)

	for _, i := range getInterfaceSlice(r) {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		name := getStringOrEmpty(m, "name")
		value := getStringOrEmpty(m, "value")
		model := &models.NameAndValue{
			Name:  &name,
			Value: &value,
		}
		t = append(t, model)
	}
	return t
}

// retrieve resource custom properties (techops version - json object input)
func GetPropertiesTechops(d *schema.ResourceData) (t []*models.NameAndValue) {
	// interate through hashmap to get custom/system properties
	if r, ok := d.GetOk("custom_properties"); ok {
		props, ok := getMap(r)
		if !ok {
			return t
		}
		for k, v := range props {
			key := k
			value, isString := v.(string)
			if !isString && v != nil {
				log.Printf("[WARN] expected string for custom property %q, got %T", key, v)
			}
			t = append(t, &models.NameAndValue{Name: &key, Value: &value})
		}
	}
	return
}

// remove an item from array
func Remove(s []string, r string) []string {
	for i, v := range s {
		if v == r {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}

// IsNotFoundError checks whether an API error indicates a missing resource.
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	errText := strings.ToLower(err.Error())
	return strings.Contains(errText, "[404]") ||
		strings.Contains(errText, " status 404") ||
		strings.Contains(errText, "not found")
}

// retrieve CloudCollectorConfig Objects
func GetCloudCollectorConfigs(d []interface{}) (t []*models.CloudCollectorConfig) {
	for _, i := range d {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		appliesTo := getStringPtr(m, "applies_to")
		collectorID := getInt32Ptr(m, "collector_id")
		priority := getInt32Ptr(m, "priority")
		model := &models.CloudCollectorConfig{
			AppliesTo:                    appliesTo,
			AutoBalancedCollectorGroupID: getInt32OrZero(m, "auto_balanced_collector_group_id"),
			CollectorID:                  collectorID,
			Priority:                     priority,
			UsePublicIP:                  getBoolOrFalse(m, "use_public_ip"),
		}
		t = append(t, model)
	}
	return
}

// retrieve CloudTagFilter Objects
func GetCloudTagFilters(d []interface{}) (t []*models.CloudTagFilter) {
	for _, i := range d {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		name := getStringPtr(m, "name")
		operation := getStringPtr(m, "operation")
		value := getStringPtr(m, "value")
		model := &models.CloudTagFilter{
			Name:      name,
			Operation: operation,
			Value:     value,
		}
		t = append(t, model)
	}
	return
}
func GetResourceProperties(d []interface{}) (t []*models.DeviceProperty) {
	for _, i := range d {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		name := getStringPtr(m, "name")
		value := getStringPtr(m, "value")
		model := &models.DeviceProperty{
			Name:  name,
			Value: value,
		}
		t = append(t, model)
	}
	return
}

func ConvertSetToStringSlice(set *schema.Set) (slice []string) {
	if set == nil {
		return
	}
	slice = StringSliceFromValue(set)
	return
}

// ExpandJSONString parses a JSON document supplied as a string (e.g. via
// jsonencode(...) or file(...)) into a generic Go value so it can be sent to the
// API with its original structure and value types (objects, arrays, numbers,
// booleans) preserved. An empty string yields nil so the field is omitted, and
// an unparseable string is passed through unchanged.
func ExpandJSONString(raw string) interface{} {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var parsed interface{}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		log.Printf("[WARN] value is not valid JSON, sending as a raw string: %v", err)
		return raw
	}
	return parsed
}

// FlattenJSONToString serializes a generic value returned by the API back into a
// JSON string for storage in a TypeString schema field.
func FlattenJSONToString(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		log.Printf("[WARN] failed to serialize value to JSON: %v", err)
		return ""
	}
	return string(b)
}

// SuppressEquivalentJSON suppresses diffs between two JSON documents that are
// semantically equal but differ only in key ordering or whitespace, preventing
// perpetual drift when the API echoes back a normalized document.
func SuppressEquivalentJSON(_ string, oldValue, newValue string, _ *schema.ResourceData) bool {
	if oldValue == newValue {
		return true
	}

	oldTrimmed := strings.TrimSpace(oldValue)
	newTrimmed := strings.TrimSpace(newValue)
	// Keep create-time and cleared-value diffs visible.
	if oldTrimmed == "" || newTrimmed == "" {
		return false
	}

	var oldJSON, newJSON interface{}
	if err := json.Unmarshal([]byte(oldTrimmed), &oldJSON); err != nil {
		return false
	}
	if err := json.Unmarshal([]byte(newTrimmed), &newJSON); err != nil {
		return false
	}
	return reflect.DeepEqual(oldJSON, newJSON)
}

// canonicalPropertyValue returns a serialization-independent form of a
// name/value property value, so that two encodings of the same JSON document
// compare equal.
//
// Only JSON objects and arrays are canonicalized. Those are the values whose
// serialization is ambiguous (key order, indentation, escaping) and which the
// API re-serializes when it stores them, the Service Insight membership document
// held in "predef.bizservice.members" being the common case. Anything else,
// including JSON-looking scalars such as "1.50", is returned untouched so that a
// genuine change to a plain property is never hidden.
func canonicalPropertyValue(value string) string {
	trimmed := strings.TrimSpace(value)
	if !strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "[") {
		return value
	}

	var parsed interface{}
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return value
	}
	canonical, err := json.Marshal(parsed)
	if err != nil {
		return value
	}
	return string(canonical)
}

// HashNameAndValue is the TypeSet element hash for every name/value property
// collection (custom_properties, system_properties, resource_ids, ...).
//
// A set element is identified by its hash, so hashing the value verbatim makes a
// property whose JSON the API re-serialized (same document, different key order
// or whitespace) look like a different element, which Terraform can only report
// as "remove this element, add that element" on every plan and apply. Hashing
// the canonical form keeps such a property as a single stable element.
func HashNameAndValue(v interface{}) int {
	property, ok := v.(map[string]interface{})
	if !ok {
		return 0
	}

	name, _ := property["name"].(string)
	value, _ := property["value"].(string)
	canonicalValue := canonicalPropertyValue(value)

	// Length prefixes keep ("ab", "c") and ("a", "bc") from hashing alike.
	return schema.HashString(fmt.Sprintf("%d:%s%d:%s", len(name), name, len(canonicalValue), canonicalValue))
}

// PreserveEquivalentProperties returns apiProperties with every value the API
// only re-serialized replaced by the value already held under the same property
// name, which during a read is the practitioner's own configuration.
//
// Storing the API's serialization instead would leave state and configuration
// textually different for the rest of the resource's life, so the value would be
// rewritten on every apply even though nothing about it changed. Values that
// genuinely differ, and properties absent from the configuration, are returned
// exactly as the API reported them.
func PreserveEquivalentProperties(d *schema.ResourceData, key string, apiProperties []*models.NameAndValue) []*models.NameAndValue {
	if d == nil || len(apiProperties) == 0 {
		return apiProperties
	}

	knownValues := propertyValuesByName(d.Get(key))
	if len(knownValues) == 0 {
		return apiProperties
	}

	preserved := make([]*models.NameAndValue, 0, len(apiProperties))
	for _, apiProperty := range apiProperties {
		if apiProperty == nil || apiProperty.Name == nil || apiProperty.Value == nil {
			preserved = append(preserved, apiProperty)
			continue
		}

		name := *apiProperty.Name
		value := *apiProperty.Value
		for _, knownValue := range knownValues[name] {
			if knownValue != value && canonicalPropertyValue(knownValue) == canonicalPropertyValue(value) {
				value = knownValue
				break
			}
		}

		if value == *apiProperty.Value {
			preserved = append(preserved, apiProperty)
			continue
		}
		preserved = append(preserved, &models.NameAndValue{Name: &name, Value: &value})
	}
	return preserved
}

// propertyValuesByName groups the values currently held for a name/value
// property collection by property name, accepting both the set form used by
// resources and the list form used by data sources. A property name can
// legitimately repeat, so each name maps to every value recorded for it.
func propertyValuesByName(raw interface{}) map[string][]string {
	var list []interface{}
	switch typed := raw.(type) {
	case *schema.Set:
		list = typed.List()
	case []interface{}:
		list = typed
	default:
		return nil
	}

	values := make(map[string][]string, len(list))
	for _, element := range list {
		property, ok := element.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := property["name"].(string)
		value, _ := property["value"].(string)
		values[name] = append(values[name], value)
	}
	return values
}

// retrieve resource widget tokens from resource structure
func GetPropFromWTMap(d *schema.ResourceData, key string) (t []*models.WidgetToken) {
	if r, ok := d.GetOk(key); ok {
		return getPropFromWTInterface(r)
	}
	return
}

func getPropFromWTInterface(r interface{}) (t []*models.WidgetToken) {
	for _, i := range getInterfaceSlice(r) {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		model := &models.WidgetToken{
			Name:  getStringOrEmpty(m, "name"),
			Value: getStringOrEmpty(m, "value"),
		}
		t = append(t, model)
	}
	return
}

// retrieve resource widget tokens from resource structure
func GetPropFromPriviligeMap(d *schema.ResourceData, key string) (t []*models.Privilege) {
	if r, ok := d.GetOk(key); ok {
		return getPropFromPrivilegeInterface(r)
	}
	return
}

func getPropFromPrivilegeInterface(r interface{}) (t []*models.Privilege) {
	for _, i := range getInterfaceSlice(r) {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		model := &models.Privilege{
			ObjectID:   getStringPtr(m, "object_id"),
			ObjectType: getStringPtr(m, "object_type"),
			Operation:  getStringPtr(m, "operation"),
		}
		t = append(t, model)
	}
	return
}
func ConvertSetToInt32Slice(set interface{}) (slice []int32) {
	return getInt32Slice(set)
}

func GetPropFromCCMap(d *schema.ResourceData, key string) (t []*models.Recipient) {
	if r, ok := d.GetOk(key); ok {
		return getPropFromCCInterface(r)
	}
	return
}
func GetPropFromDesMap(d *schema.ResourceData, key string) (t []*models.Chain) {
	if r, ok := d.GetOk(key); ok {
		return getPropFromDesInterface(r)
	}
	return
}

func getPropFromCCInterface(r interface{}) (t []*models.Recipient) {
	for _, i := range getInterfaceSlice(r) {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		model := &models.Recipient{
			Addr:    getStringOrEmpty(m, "addr"),
			Contact: getStringOrEmpty(m, "contact"),
			Method:  getStringPtr(m, "method"),
			Type:    getStringPtr(m, "type"),
		}
		t = append(t, model)
	}
	return
}

func getPropFromDesInterface(r interface{}) (t []*models.Chain) {
	for _, i := range getInterfaceSlice(r) {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		model := &models.Chain{
			Stages: GetRecipient(getInterfaceSlice(m["stages"])),
			Type:   getStringPtr(m, "type"),
		}
		model.Period = GetPeriod(getInterfaceSlice(m["period"]))
		t = append(t, model)
	}
	return
}
func GetRecipient(d []interface{}) (t [][]*models.Recipient) {
	for _, stageData := range d {
		stage, ok := stageData.([]interface{})
		if !ok {
			if stageData != nil {
				log.Printf("[WARN] expected recipient stage list, got %T", stageData)
			}
			continue
		}
		var stageRecipients []*models.Recipient
		for _, recipientData := range stage {
			recipient, ok := getMap(recipientData)
			if !ok {
				continue
			}
			model := &models.Recipient{
				Addr:    getStringOrEmpty(recipient, "addr"),
				Contact: getStringOrEmpty(recipient, "contact"),
				Method:  getStringPtr(recipient, "method"),
				Type:    getStringPtr(recipient, "type"),
			}
			stageRecipients = append(stageRecipients, model)
		}
		t = append(t, stageRecipients)
	}
	return
}
func GetPeriod(d []interface{}) *models.Period {
	var found *models.Period
	count := 0
	for _, i := range d {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		count++
		if found != nil {
			continue
		}
		found = &models.Period{
			EndMinutes:   getInt32Ptr(m, "end_minutes"),
			StartMinutes: getInt32Ptr(m, "start_minutes"),
			Timezone:     getStringPtr(m, "timezone"),
			WeekDays:     getInt32Slice(m["week_days"]),
		}
	}
	if count > 1 {
		log.Printf("[WARN] period: %d elements present for a single-item field; keeping the first", count)
	}
	// A period with none of its three required values is malformed input, not a schedule.
	if found != nil && found.EndMinutes == nil && found.StartMinutes == nil && found.Timezone == nil {
		log.Printf("[WARN] period: no valid end_minutes, start_minutes or timezone; omitting period")
		return nil
	}
	return found
}

func GetPropFromSteps(d *schema.ResourceData, key string) (t []*models.WebCheckStep) {
	if r, ok := d.GetOk(key); ok {
		return getPropFromStepsInterface(r)
	}
	return
}

func getPropFromStepsInterface(r interface{}) (t []*models.WebCheckStep) {
	for _, i := range getInterfaceSlice(r) {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		requireAuth := getBoolOrFalse(m, "require_auth")
		useDefaultRoot := getBoolOrFalse(m, "use_default_root")
		model := &models.WebCheckStep{
			Schema:            getStringOrEmpty(m, "schema"),
			MatchType:         getStringOrEmpty(m, "match_type"),
			Description:       getStringOrEmpty(m, "description"),
			HTTPVersion:       getStringOrEmpty(m, "http_version"),
			RespType:          getStringOrEmpty(m, "resp_type"),
			ReqType:           getStringOrEmpty(m, "req_type"),
			FollowRedirection: getBoolOrFalse(m, "follow_redirection"),
			HTTPMethod:        getStringOrEmpty(m, "http_method"),
			Enable:            getBoolOrFalse(m, "enable"),
			Name:              getStringOrEmpty(m, "name"),
			Timeout:           getInt32OrZero(m, "timeout"),
			UseDefaultRoot:    &useDefaultRoot,
			PostDataEditType:  getStringOrEmpty(m, "post_data_edit_type"),
			FullpageLoad:      getBoolOrFalse(m, "fullpage_load"),
			RequireAuth:       requireAuth,
			Path:              getStringOrEmpty(m, "path"),
			HTTPHeaders:       getStringOrEmpty(m, "http_headers"),
			HTTPBody:          getStringOrEmpty(m, "http_body"),
			Keyword:           getStringOrEmpty(m, "keyword"),
			RespScript:        getStringOrEmpty(m, "resp_script"),
			Label:             getStringOrEmpty(m, "label"),
			URL:               getStringOrEmpty(m, "url"),
			InvertMatch:       getBoolOrFalse(m, "invert_match"),
			ReqScript:         getStringOrEmpty(m, "req_script"),
			Type:              getStringOrEmpty(m, "type"),
			StatusCode:        getStringOrEmpty(m, "status_code"),
		}
		if requireAuth {
			if auth := GetAuth(getInterfaceSlice(m["auth"])); auth != nil {
				model.Auth = auth
			}
		}
		t = append(t, model)
	}
	return
}

func GetPropFromUptimeSteps(d *schema.ResourceData, key string) (t []*models.UptimeWebCheckStep) {
	if r, ok := d.GetOk(key); ok {
		return getPropFromUptimeStepsInterface(r)
	}
	return
}

func getPropFromUptimeStepsInterface(r interface{}) (t []*models.UptimeWebCheckStep) {
	for _, i := range getInterfaceSlice(r) {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		requireAuth := getBoolOrFalse(m, "require_auth")
		model := &models.UptimeWebCheckStep{
			Schema:            getStringOrEmpty(m, "schema"),
			MatchType:         getStringOrEmpty(m, "match_type"),
			Description:       getStringOrEmpty(m, "description"),
			HTTPVersion:       getStringOrEmpty(m, "http_version"),
			RespType:          getStringOrEmpty(m, "resp_type"),
			ReqType:           getStringOrEmpty(m, "req_type"),
			FollowRedirection: getBoolOrFalse(m, "follow_redirection"),
			HTTPMethod:        getStringOrEmpty(m, "http_method"),
			Enable:            getBoolOrFalse(m, "enable"),
			Name:              getStringOrEmpty(m, "name"),
			Timeout:           getInt32OrZero(m, "timeout"),
			UseDefaultRoot:    getBoolOrFalse(m, "use_default_root"),
			PostDataEditType:  getStringOrEmpty(m, "post_data_edit_type"),
			FullpageLoad:      getBoolOrFalse(m, "fullpage_load"),
			RequireAuth:       requireAuth,
			Path:              getStringOrEmpty(m, "path"),
			HTTPHeaders:       getStringOrEmpty(m, "http_headers"),
			HTTPBody:          getStringOrEmpty(m, "http_body"),
			Keyword:           getStringOrEmpty(m, "keyword"),
			RespScript:        getStringOrEmpty(m, "resp_script"),
			Label:             getStringOrEmpty(m, "label"),
			URL:               getStringOrEmpty(m, "url"),
			InvertMatch:       getBoolOrFalse(m, "invert_match"),
			ReqScript:         getStringOrEmpty(m, "req_script"),
			Type:              getStringOrEmpty(m, "type"),
			StatusCode:        getStringOrEmpty(m, "status_code"),
		}
		if requireAuth {
			if auth := GetAuth(getInterfaceSlice(m["auth"])); auth != nil {
				model.Auth = auth
			}
		}
		t = append(t, model)
	}
	return
}
func GetAuth(d []interface{}) (t *models.Authentication) {
	var found *models.Authentication
	count := 0
	for _, i := range d {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		count++
		if found != nil {
			continue
		}
		found = &models.Authentication{
			Password: getStringPtr(m, "password"),
			UserName: getStringPtr(m, "user_name"),
			Type:     getStringPtr(m, "type"),
			Domain:   getStringOrEmpty(m, "domain"),
		}
	}
	if count > 1 {
		log.Printf("[WARN] auth: %d elements present for a single-item field; keeping the first", count)
	}
	return found
}

// CollectorScriptSchema is the nested schema of the collector_script block on
// logicmonitor_datasource. It is Optional so an omitted block keeps imported values.
func CollectorScriptSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"groovy_script": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"script_type": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"windows_script": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"linux_script": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"windows_cmdline": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"linux_cmdline": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"manual_connections": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"properties": {
			Type:     schema.TypeString,
			Optional: true,
		},
	}
}

// SuppressCollectorScriptIfOmitted keeps an imported collector_script when the
// configuration omits the block. A configured block with different values still diffs.
func SuppressCollectorScriptIfOmitted(k, old, new string, d *schema.ResourceData) bool {
	if !strings.HasSuffix(k, ".#") {
		return false
	}
	if new != "0" || old == "0" {
		return false
	}
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.Type().IsObjectType() {
		return true
	}
	attr := raw.GetAttr("collector_script")
	return attr.IsNull()
}

// DiscoveryScriptSchema is the nested schema of the ad_script block on
// auto_discovery_config. It is Optional so an omitted block keeps imported values.
func DiscoveryScriptSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"groovy_script": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"type": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"win_script": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"linux_script": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"win_cmdline": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"linux_cmdline": {
			Type:     schema.TypeString,
			Optional: true,
		},
	}
}

// SuppressDiscoveryScriptIfOmitted keeps an imported ad_script block when the
// configuration omits it. A configured block with different values still diffs.
func SuppressDiscoveryScriptIfOmitted(k, old, new string, d *schema.ResourceData) bool {
	if !strings.HasSuffix(k, ".#") || !strings.Contains(k, "ad_script") {
		return false
	}
	if new != "0" || old == "0" {
		return false
	}
	return rawConfigOmitsAdScript(d)
}

// rawConfigOmitsAdScript reports that auto_discovery_config.ad_script is absent from config.
func rawConfigOmitsAdScript(d *schema.ResourceData) bool {
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.Type().IsObjectType() {
		return true
	}
	cfg := raw.GetAttr("auto_discovery_config")
	if cfg.IsNull() || !cfg.IsKnown() {
		return cfg.IsNull()
	}
	if !(cfg.Type().IsListType() || cfg.Type().IsTupleType()) || cfg.LengthInt() == 0 {
		return true
	}
	first := cfg.Index(cty.NumberIntVal(0))
	if first.IsNull() || !first.IsKnown() || !first.Type().IsObjectType() || !first.Type().HasAttribute("ad_script") {
		return true
	}
	return first.GetAttr("ad_script").IsNull()
}

// DiscoveryMethodProperties splits an API discovery method into the name-only
// method block and the ad_script block. The other method fields are exposed by
// DiscoveryMethodExtras as the datasource-level discovery_method_extras attribute.
func DiscoveryMethodProperties(m *models.AutoDiscoveryMethod) ([]interface{}, []interface{}) {
	if m == nil {
		return []interface{}{}, []interface{}{}
	}
	name := ""
	if m.Name != nil {
		name = *m.Name
	}
	method := []interface{}{map[string]interface{}{"name": name}}
	script := map[string]interface{}{}
	hasScript := false
	setScript := func(tfKey, value string) {
		if value == "" {
			return
		}
		script[tfKey] = value
		hasScript = true
	}
	setScript("groovy_script", m.GroovyScript)
	setScript("type", m.Type)
	setScript("win_script", m.WinScript)
	setScript("linux_script", m.LinuxScript)
	setScript("win_cmdline", m.WinCmdline)
	setScript("linux_cmdline", m.LinuxCmdline)
	var scriptBlock []interface{}
	if hasScript {
		scriptBlock = []interface{}{script}
	} else {
		scriptBlock = []interface{}{}
	}
	return method, scriptBlock
}

// DiscoveryMethodExtras returns the JSON of the additional discovery method fields the
// API returned, or "" when there are none. The value backs the computed, sensitive
// datasource-level discovery_method_extras attribute, which is top-level (like
// collector_attribute_extras) because ResourceDiff.SetNewComputed only accepts
// top-level keys.
func DiscoveryMethodExtras(cfg *models.AutoDiscoveryConfiguration) string {
	if cfg == nil || cfg.Method == nil {
		return ""
	}
	return FlattenCollectorExtrasJSON(cfg.Method.AutoDiscoveryMethodAdditionalProperties)
}

// ApplyDiscoveryMethodExtras copies the discovery_method_extras JSON onto the method of
// cfg so the additional fields are sent back to the API. It does nothing when cfg or
// its method is nil, or when extras is empty or not a JSON object.
func ApplyDiscoveryMethodExtras(cfg *models.AutoDiscoveryConfiguration, extras string) {
	if cfg == nil || cfg.Method == nil {
		return
	}
	if parsed := ExpandCollectorExtrasJSON(extras); parsed != nil {
		cfg.Method.AutoDiscoveryMethodAdditionalProperties = parsed
	}
}

// DiscoveryMethodFromConfig builds the API method from the name-only method block and
// the optional ad_script block. The additional method fields are applied separately
// by ApplyDiscoveryMethodExtras from the datasource-level discovery_method_extras.
func DiscoveryMethodFromConfig(d map[string]interface{}) *models.AutoDiscoveryMethod {
	if d == nil {
		return nil
	}
	methods := getInterfaceSlice(d["method"])
	if len(methods) == 0 {
		return nil
	}
	methodMap := MapFromValue(methods[0])
	name := getStringOrEmpty(methodMap, "name")
	out := &models.AutoDiscoveryMethod{Name: &name}
	scripts := getInterfaceSlice(d["ad_script"])
	if len(scripts) > 0 {
		script := MapFromValue(scripts[0])
		out.GroovyScript = getStringOrEmpty(script, "groovy_script")
		out.Type = getStringOrEmpty(script, "type")
		out.WinScript = getStringOrEmpty(script, "win_script")
		out.LinuxScript = getStringOrEmpty(script, "linux_script")
		out.WinCmdline = getStringOrEmpty(script, "win_cmdline")
		out.LinuxCmdline = getStringOrEmpty(script, "linux_cmdline")
	}
	return out
}

// FlattenCollectorExtrasJSON marshals the additional collector fields with
// sorted keys so state stays stable across refreshes.
func FlattenCollectorExtrasJSON(extras map[string]interface{}) string {
	if len(extras) == 0 {
		return ""
	}
	return FlattenJSONToString(extras)
}

// ExpandCollectorExtrasJSON parses collector_attribute_extras back into a map.
func ExpandCollectorExtrasJSON(raw string) map[string]interface{} {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	v := ExpandJSONString(raw)
	if m, ok := v.(map[string]interface{}); ok {
		return m
	}
	return nil
}

// SetDatasourceCollectorAttributeState writes the name-only collector_attribute,
// the collector_script block, and the read-only collector_attribute_extras from a
// CollectorAttribute API model.
func SetDatasourceCollectorAttributeState(d *schema.ResourceData, m *models.CollectorAttribute) {
	if m == nil {
		d.Set("collector_attribute", []interface{}{})
		d.Set("collector_script", []interface{}{})
		d.Set("collector_attribute_extras", "")
		return
	}

	name := ""
	if m.Name != nil {
		name = *m.Name
	}
	d.Set("collector_attribute", []interface{}{
		map[string]interface{}{"name": name},
	})

	script := map[string]interface{}{}
	hasScript := false
	setScript := func(tfKey, value string) {
		if value == "" {
			return
		}
		script[tfKey] = value
		hasScript = true
	}
	setScript("groovy_script", m.GroovyScript)
	setScript("script_type", m.ScriptType)
	setScript("windows_script", m.WindowsScript)
	setScript("linux_script", m.LinuxScript)
	setScript("windows_cmdline", m.WindowsCmdline)
	setScript("linux_cmdline", m.LinuxCmdline)
	setScript("manual_connections", m.ManualConnections)
	setScript("properties", m.Properties)
	if hasScript {
		d.Set("collector_script", []interface{}{script})
	} else {
		d.Set("collector_script", []interface{}{})
	}

	d.Set("collector_attribute_extras", FlattenCollectorExtrasJSON(m.CollectorAttributeAdditionalProperties))
}

// DatasourceCollectorAttributeProperties returns the collector_script and
// collector_attribute_extras values for list/sub-resource flattening.
func DatasourceCollectorAttributeProperties(m *models.CollectorAttribute) (script []interface{}, extras string) {
	script = []interface{}{}
	if m == nil {
		return script, ""
	}
	block := map[string]interface{}{}
	hasScript := false
	setScript := func(tfKey, value string) {
		if value == "" {
			return
		}
		block[tfKey] = value
		hasScript = true
	}
	setScript("groovy_script", m.GroovyScript)
	setScript("script_type", m.ScriptType)
	setScript("windows_script", m.WindowsScript)
	setScript("linux_script", m.LinuxScript)
	setScript("windows_cmdline", m.WindowsCmdline)
	setScript("linux_cmdline", m.LinuxCmdline)
	setScript("manual_connections", m.ManualConnections)
	setScript("properties", m.Properties)
	if hasScript {
		script = []interface{}{block}
	}
	return script, FlattenCollectorExtrasJSON(m.CollectorAttributeAdditionalProperties)
}

// DatasourceCollectorAttributeModel rebuilds a CollectorAttribute for create/update
// from collector_attribute (name), collector_script, and collector_attribute_extras.
// When the collector name changes, extras from the previous type are not copied.
func DatasourceCollectorAttributeModel(d *schema.ResourceData) *models.CollectorAttribute {
	name := ""
	if v, ok := d.GetOk("collector_attribute"); ok {
		if list, ok := v.([]interface{}); ok && len(list) > 0 {
			if m, ok := list[0].(map[string]interface{}); ok {
				name, _ = m["name"].(string)
			}
		}
	}
	if name == "" {
		return nil
	}

	out := &models.CollectorAttribute{Name: &name}

	if v := d.Get("collector_script"); v != nil {
		if list, ok := v.([]interface{}); ok && len(list) > 0 && list[0] != nil {
			if m, ok := list[0].(map[string]interface{}); ok {
				if s, ok := m["groovy_script"].(string); ok {
					out.GroovyScript = s
				}
				if s, ok := m["script_type"].(string); ok {
					out.ScriptType = s
				}
				if s, ok := m["windows_script"].(string); ok {
					out.WindowsScript = s
				}
				if s, ok := m["linux_script"].(string); ok {
					out.LinuxScript = s
				}
				if s, ok := m["windows_cmdline"].(string); ok {
					out.WindowsCmdline = s
				}
				if s, ok := m["linux_cmdline"].(string); ok {
					out.LinuxCmdline = s
				}
				if s, ok := m["manual_connections"].(string); ok {
					out.ManualConnections = s
				}
				if s, ok := m["properties"].(string); ok {
					out.Properties = s
				}
			}
		}
	}

	// Skip extras only when the collector type actually changed from a prior
	// non-empty name. HasChange alone is true on create with TestResourceDataRaw.
	if !collectorAttributeNameChanged(d) {
		if extras, ok := d.Get("collector_attribute_extras").(string); ok {
			out.CollectorAttributeAdditionalProperties = ExpandCollectorExtrasJSON(extras)
		}
	}

	return out
}

// collectorAttributeNameChanged reports a real collector type change from one
// non-empty name to another. Empty old values (create) are not treated as a change.
func collectorAttributeNameChanged(d *schema.ResourceData) bool {
	oldName, newName := "", ""
	if d.HasChange("collector_attribute.0.name") {
		oldRaw, newRaw := d.GetChange("collector_attribute.0.name")
		oldName, _ = oldRaw.(string)
		newName, _ = newRaw.(string)
	} else if d.HasChange("collector_attribute") {
		oldRaw, newRaw := d.GetChange("collector_attribute")
		oldName = collectorNameFromRaw(oldRaw)
		newName = collectorNameFromRaw(newRaw)
	} else {
		return false
	}
	return oldName != "" && oldName != newName
}

func collectorNameFromRaw(raw interface{}) string {
	list, ok := raw.([]interface{})
	if !ok || len(list) == 0 || list[0] == nil {
		return ""
	}
	m, ok := list[0].(map[string]interface{})
	if !ok {
		return ""
	}
	name, _ := m["name"].(string)
	return name
}
func GetPropFromDatapoint(d *schema.ResourceData, key string) (t []*models.DataPoint) {
	if r, ok := d.GetOk(key); ok {
		return getPropFromDPInterface(r)
	}
	return
}
func getPropFromDPInterface(r interface{}) (t []*models.DataPoint) {
	for _, i := range getInterfaceSlice(r) {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		name := getStringOrEmpty(m, "name")
		model := &models.DataPoint{
			Name:                          &name,
			Description:                   getStringOrEmpty(m, "description"),
			AlertForNoData:                getInt32OrZero(m, "alert_for_no_data"),
			PostProcessorParam:            getStringOrEmpty(m, "post_processor_param"),
			PostProcessorMethod:           getStringOrEmpty(m, "post_processor_method"),
			MaxDigits:                     getInt32OrZero(m, "max_digits"),
			AlertClearTransitionInterval:  getInt32OrZero(m, "alert_clear_transition_interval"),
			AlertTransitionInterval:       getInt32OrZero(m, "alert_transition_interval"),
			DataType:                      getInt32OrZero(m, "data_type"),
			MaxValue:                      getStringOrEmpty(m, "max_value"),
			MinValue:                      getStringOrEmpty(m, "min_value"),
			AlertBody:                     getStringOrEmpty(m, "alert_body"),
			AlertSubject:                  getStringOrEmpty(m, "alert_subject"),
			AlertExpr:                     getStringOrEmpty(m, "alert_expr"),
			AlertExprNote:                 getStringOrEmpty(m, "alert_expr_note"),
			Type:                          getInt32OrZero(m, "type"),
			RawDataFieldName:              getStringOrEmpty(m, "raw_data_field_name"),
			UserParam1:                    getStringOrEmpty(m, "user_param1"),
			UserParam2:                    getStringOrEmpty(m, "user_param2"),
			UserParam3:                    getStringOrEmpty(m, "user_param3"),
			OriginID:                      getStringOrEmpty(m, "origin_id"),
			AdAdvSettingEnabled:           getBoolOrFalse(m, "ad_adv_setting_enabled"),
			WarnAdAdvSetting:              getStringOrEmpty(m, "warn_ad_adv_setting"),
			ErrorAdAdvSetting:             getStringOrEmpty(m, "error_ad_adv_setting"),
			CriticalAdAdvSetting:          getStringOrEmpty(m, "critical_ad_adv_setting"),
			EnableAnomalyAlertSuppression: getStringOrEmpty(m, "enable_anomaly_alert_suppression"),
		}
		t = append(t, model)
	}
	return
}
func GetPropFromLocationMap(d *schema.ResourceData, key string) (t *models.WebsiteLocation) {
	if r, ok := d.GetOk(key); ok {
		return getPropFromLocInterface(r)
	}
	return
}
func getPropFromLocInterface(r interface{}) (t *models.WebsiteLocation) {
	var found *models.WebsiteLocation
	count := 0
	for _, i := range getInterfaceSlice(r) {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		count++
		if found != nil {
			continue
		}
		found = &models.WebsiteLocation{
			CollectorIds: getInt32Slice(m["collector_ids"]),
			SmgIds:       getInt32Slice(m["smg_ids"]),
			All:          getBoolOrFalse(m, "all"),
		}
	}
	if count > 1 {
		log.Printf("[WARN] test location: %d elements present for a single-item field; keeping the first", count)
	}
	return found
}
func GetFilters(d []interface{}) []*models.AutoDiscoveryFilter {
	var filters []*models.AutoDiscoveryFilter
	for _, i := range d {
		m, ok := getMap(i)
		if !ok {
			continue
		}
		model := &models.AutoDiscoveryFilter{
			Attribute: getStringPtr(m, "attribute"),
			Comment:   getStringOrEmpty(m, "comment"),
			Operation: getStringPtr(m, "operation"),
			Value:     getStringOrEmpty(m, "value"),
		}
		filters = append(filters, model)
	}
	return filters
}

// ConformToSchema converts flattened sub-resource data (a slice of
// map[string]interface{} or *map[string]interface{}, as returned by the generated
// Set<Model>SubResourceData functions) into a value that ResourceData.Set accepts
// for a list attribute whose element is a *schema.Resource with the given attributes.
//
// ResourceData.Set rejects the entire list when any nested value has an unexpected
// type, so loosely typed API fields are coerced:
//   - TypeMap attributes with string elements keep string values and JSON-encode
//     any other non-nil value (numbers, booleans, nested objects).
//   - Nested list/set attributes whose element is a *schema.Resource are converted
//     recursively.
//   - Keys without a matching attribute schema are dropped.
//
// All other values are passed through unchanged.
func ConformToSchema(items interface{}, attrs map[string]*schema.Schema) []interface{} {
	out := []interface{}{}
	rv := reflect.ValueOf(items)
	if !rv.IsValid() || (rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array) {
		return out
	}
	for i := 0; i < rv.Len(); i++ {
		item, ok := asStringKeyedMap(rv.Index(i).Interface())
		if !ok {
			continue
		}
		conformed := make(map[string]interface{}, len(item))
		for key, value := range item {
			if attr, known := attrs[key]; known {
				conformed[key] = conformValueToSchema(value, attr)
			}
		}
		out = append(out, conformed)
	}
	return out
}

// conformValueToSchema coerces a single attribute value for ConformToSchema.
func conformValueToSchema(value interface{}, attr *schema.Schema) interface{} {
	switch attr.Type {
	case schema.TypeMap:
		if elem, ok := attr.Elem.(*schema.Schema); ok && elem.Type != schema.TypeString {
			return value
		}
		m, ok := asStringKeyedMap(value)
		if !ok {
			return nil
		}
		result := make(map[string]interface{}, len(m))
		for k, v := range m {
			switch typed := v.(type) {
			case nil:
			case string:
				result[k] = typed
			default:
				if encoded, err := json.Marshal(typed); err == nil {
					result[k] = string(encoded)
				} else {
					result[k] = fmt.Sprintf("%v", typed)
				}
			}
		}
		return result
	case schema.TypeList, schema.TypeSet:
		if nested, ok := attr.Elem.(*schema.Resource); ok {
			return ConformToSchema(value, nested.SchemaMap())
		}
	}
	return value
}

// asStringKeyedMap returns v as a map[string]interface{} when v is a non-nil map
// (or pointer to a map) with string keys.
func asStringKeyedMap(v interface{}) (map[string]interface{}, bool) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return nil, false
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Map || rv.IsNil() || rv.Type().Key().Kind() != reflect.String {
		return nil, false
	}
	out := make(map[string]interface{}, rv.Len())
	iter := rv.MapRange()
	for iter.Next() {
		out[iter.Key().String()] = iter.Value().Interface()
	}
	return out, true
}

// FetchAllPages drives the generic offset/size pagination loop shared by
// every plural ("list") data source reader, typed and polymorphic alike.
//
// fetchPage is called with increasing offsets; it must fetch exactly one
// page and report how many items that page contained plus the API's
// reported running total. FetchAllPages itself never touches the fetched
// items directly -- callers accumulate them (e.g. into a slice) from within
// fetchPage's closure -- so this helper has no model-specific type.
//
// Paging stops as soon as:
//   - fetchPage returns an error (propagated to the caller), or
//   - a page reports zero items (nothing left to fetch), or
//   - the running count of fetched items reaches total, or
//   - maxIterations pages have been fetched, a safety cap against a
//     misbehaving total/items response that would otherwise loop forever.
//
// The offset passed to fetchPage advances by the number of items the
// previous page actually contained rather than by pageSize, so a server
// that caps the effective page size below what was requested is still
// paged through correctly instead of skipping or re-fetching records.
func FetchAllPages(pageSize int32, fetchPage func(offset, size int32) (items int, total int32, err error)) error {
	const maxIterations = 1000

	var fetched int32
	offset := int32(0)
	for i := 0; i < maxIterations; i++ {
		items, total, err := fetchPage(offset, pageSize)
		if err != nil {
			return err
		}

		fetched += int32(items)
		if items == 0 || fetched >= total {
			return nil
		}

		offset += int32(items)
	}

	return nil
}

// StringList converts a list-of-strings value, as returned by ResourceData.Get
// for a TypeList of TypeString, into a []string. Non-string elements are skipped,
// and a nil or non-list input yields nil.
func StringList(raw interface{}) []string {
	list, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, v := range list {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// FieldNameValidator returns a schema validator that accepts only the keys of
// attrs. Plural data sources pass their item attributes, so a misspelled entry in
// the "fields" argument fails at plan time with the list of valid names.
func FieldNameValidator(attrs map[string]*schema.Schema) schema.SchemaValidateFunc {
	names := make([]string, 0, len(attrs))
	for name := range attrs {
		names = append(names, name)
	}
	sort.Strings(names)
	return func(v interface{}, key string) ([]string, []error) {
		s, ok := v.(string)
		if !ok {
			return nil, []error{fmt.Errorf("%s: expected a string", key)}
		}
		if _, known := attrs[s]; known {
			return nil, nil
		}
		return nil, []error{fmt.Errorf("%s: unknown field %q, expected one of: %s", key, s, strings.Join(names, ", "))}
	}
}

// BuildFieldsParam translates the Terraform attribute names chosen in a plural
// data source's "fields" argument into the comma-separated value of the
// LogicMonitor "fields" query parameter.
//
// Each name is mapped to its API field name through apiNames. "id" is always
// requested so every returned item stays identifiable, and duplicate API names
// are sent once. A mapped value may hold several comma-separated API names, which
// is how a widget variant block maps to the top-level fields it is built from.
// When no fields are selected it returns nil, which leaves the
// query parameter unset so the API returns its default field set.
//
// An error is returned when a requested name has no entry in apiNames.
func BuildFieldsParam(selected []string, apiNames map[string]string) (*string, error) {
	if len(selected) == 0 {
		return nil, nil
	}
	requested := append([]string{"id"}, selected...)
	seen := make(map[string]bool, len(requested))
	apiFields := make([]string, 0, len(requested))
	for _, tfName := range requested {
		apiName, ok := apiNames[tfName]
		if !ok {
			return nil, fmt.Errorf("unknown field %q in fields", tfName)
		}
		if seen[apiName] {
			continue
		}
		for _, name := range strings.Split(apiName, ",") {
			if seen[name] {
				continue
			}
			seen[name] = true
			apiFields = append(apiFields, name)
		}
	}
	value := strings.Join(apiFields, ",")
	return &value, nil
}

// KeepFields removes every attribute of each item that was not selected in a
// plural data source's "fields" argument, so the values the API returned for
// unselected attributes never reach state. The SDK stores such attributes as
// zero values (for example "", 0, or false), not null.
// "id" is always kept. When selected is empty, items are returned unchanged.
//
// Items are modified in place and the same slice is returned.
func KeepFields(items []interface{}, selected []string) []interface{} {
	if len(selected) == 0 {
		return items
	}
	keep := make(map[string]bool, len(selected)+1)
	keep["id"] = true
	for _, name := range selected {
		keep[name] = true
	}
	for _, raw := range items {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		for key := range item {
			if !keep[key] {
				delete(item, key)
			}
		}
	}
	return items
}

// DefaultMaxResponseMB is the default value of the plural data sources'
// "max_response_mb" argument. It leaves a safety margin below MaxResponseMB.
const DefaultMaxResponseMB = 230

// MaxResponseMB is the gRPC message limit, in MiB, that Terraform enforces on
// a single provider response. A plural data source returns all of its items in
// one message, so a read that needs more than this fails after every page has
// already been fetched.
const MaxResponseMB = 256

const (
	// projectionMinItems is how many items must have been seen before the
	// running average is trusted to project the size of the whole response.
	projectionMinItems = 100
	// sampleMinPages is the smallest number of pages for which sampled
	// pre-flight pages are fetched; smaller reads are fetched in full anyway.
	sampleMinPages = 8
	// sampleTriggerPercent is how much of the limit the page-1 projection must
	// reach before sampled pages are fetched.
	sampleTriggerPercent = 25
	// bytesPerMB converts mebibytes to bytes.
	bytesPerMB = int64(1) << 20
)

// ResponseTooLargeError is returned by a plural data source read when the
// response it would build is, or is projected to be, larger than the limits set
// by "max_response_mb". Readers return it as is, without the
// "unexpected:" prefix used for API failures, because it describes a
// configuration problem the user can fix.
type ResponseTooLargeError struct {
	// Message is the complete, user-facing explanation, including the
	// suggested ways to shrink the response.
	Message string
}

// Error implements the error interface.
func (e *ResponseTooLargeError) Error() string {
	return e.Message
}

// ListReadDiagnostics converts an error returned while reading a plural data
// source into diagnostics. A *ResponseTooLargeError is reported as is, because
// it describes a configuration problem the user can fix; any other error is an
// API or decoding failure and gets the usual "unexpected:" prefix.
func ListReadDiagnostics(err error) diag.Diagnostics {
	var tooLarge *ResponseTooLargeError
	if errors.As(err, &tooLarge) {
		return diag.FromErr(tooLarge)
	}
	return diag.Errorf("unexpected: %s", err)
}

// responseTooLargeAdvice is appended to every ResponseTooLargeError message.
const responseTooLargeAdvice = `Narrow "filter", set "fields" to drop large attributes (for example custom_properties), run with count_only = true to check sizes first, or split the read into several data sources.`

// ValidateIntRange returns a schema validator that accepts integers between min
// and max, inclusive. The SDK "validation" package is not vendored, so the
// plural data sources use this for "max_response_mb".
func ValidateIntRange(min, max int) schema.SchemaValidateFunc {
	return func(v interface{}, key string) ([]string, []error) {
		n, ok := v.(int)
		if !ok {
			return nil, []error{fmt.Errorf("%s: expected an integer", key)}
		}
		if n < min || n > max {
			return nil, []error{fmt.Errorf("%s: expected a value between %d and %d, got %d", key, min, max, n)}
		}
		return nil, nil
	}
}

// msgpackStringSize returns the encoded size of a msgpack string of n bytes.
func msgpackStringSize(n int) int64 {
	switch {
	case n < 32:
		return int64(n) + 1
	case n < 256:
		return int64(n) + 2
	case n < 65536:
		return int64(n) + 3
	default:
		return int64(n) + 5
	}
}

// msgpackCollectionHeader returns the encoded size of an array or map header
// for a collection of n elements.
func msgpackCollectionHeader(n int) int64 {
	switch {
	case n < 16:
		return 1
	case n < 65536:
		return 3
	default:
		return 5
	}
}

// msgpackIntSize returns the encoded size of the integer n using the smallest
// msgpack representation.
func msgpackIntSize(n int64) int64 {
	if n < 0 {
		n = -n
	}
	switch {
	case n < 128:
		return 1
	case n < 256:
		return 2
	case n < 65536:
		return 3
	case n < 1<<32:
		return 5
	default:
		return 9
	}
}

// toInt64 converts the integer-like and float-like values that a data source
// item can hold into an int64. The boolean result is false for other types.
func toInt64(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		return int64(n), true
	case float32:
		return int64(n), true
	}
	return 0, false
}

// listElements returns the elements of a list or set value as a slice. A
// *schema.Set, a []interface{}, and any other slice type are accepted; any
// other value yields nil.
func listElements(v interface{}) []interface{} {
	switch typed := v.(type) {
	case nil:
		return nil
	case []interface{}:
		return typed
	case *schema.Set:
		if typed == nil {
			return nil
		}
		return typed.List()
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice {
		return nil
	}
	out := make([]interface{}, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Interface()
	}
	return out
}

// derefScalar returns the value v points to when v is a non-nil pointer, and nil
// when v is a nil pointer. Any other value is returned unchanged. API models hold
// required attributes as pointers (for example *string), which the SDK
// dereferences when it stores them, so the size estimate must do the same.
func derefScalar(v interface{}) interface{} {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr {
		return v
	}
	if rv.IsNil() {
		return nil
	}
	return rv.Elem().Interface()
}

// estimateValueSize returns the approximate msgpack-encoded size of v, which
// holds the value of one attribute described by s. A nil or mismatched value is
// sized as the zero value of the attribute, because the SDK stores zero values
// for every schema attribute of an item whether or not it was returned.
func estimateValueSize(v interface{}, s *schema.Schema) int64 {
	switch s.Type {
	case schema.TypeBool:
		return 1
	case schema.TypeInt:
		n, _ := toInt64(derefScalar(v))
		return msgpackIntSize(n)
	case schema.TypeFloat:
		return 9
	case schema.TypeString:
		str, _ := derefScalar(v).(string)
		return msgpackStringSize(len(str))
	case schema.TypeList, schema.TypeSet:
		elems := listElements(v)
		size := msgpackCollectionHeader(len(elems))
		for _, elem := range elems {
			size += estimateElemSize(elem, s.Elem)
		}
		return size
	case schema.TypeMap:
		m, _ := asStringKeyedMap(v)
		size := msgpackCollectionHeader(len(m))
		for key, val := range m {
			size += msgpackStringSize(len(key)) + estimateElemSize(val, s.Elem)
		}
		return size
	}
	return 1
}

// estimateElemSize returns the approximate msgpack-encoded size of one element
// of a collection whose Elem is elem: a nested *schema.Resource, a
// *schema.Schema, or nil (strings).
func estimateElemSize(v interface{}, elem interface{}) int64 {
	switch e := elem.(type) {
	case *schema.Resource:
		m, _ := asStringKeyedMap(v)
		return estimateObjectSize(m, e.Schema)
	case *schema.Schema:
		return estimateValueSize(v, e)
	}
	str, _ := derefScalar(v).(string)
	return msgpackStringSize(len(str))
}

// estimateObjectSize returns the approximate msgpack-encoded size of an object
// with one entry for every attribute in attrs, taking values from m.
func estimateObjectSize(m map[string]interface{}, attrs map[string]*schema.Schema) int64 {
	size := msgpackCollectionHeader(len(attrs))
	for name, attr := range attrs {
		size += msgpackStringSize(len(name)) + estimateValueSize(m[name], attr)
	}
	return size
}

// EstimateEncodedSize returns the approximate number of bytes that items will
// occupy in the msgpack-encoded response sent to Terraform.
//
// It walks every attribute of attrs for every item, and not only the keys that
// are present in the item, because the SDK stores a zero value for each
// attribute that was not returned (or was dropped by KeepFields), so the key
// and a small value are still sent. Nested resources, lists, sets, and maps are
// sized recursively. The result is an estimate, intended to be within a few
// percent of the real encoding.
func EstimateEncodedSize(items []interface{}, attrs map[string]*schema.Schema) int64 {
	var total int64
	for _, raw := range items {
		item, _ := raw.(map[string]interface{})
		total += estimateObjectSize(item, attrs)
	}
	return total
}

// ResponseBudget tracks how large the response of a plural data source is
// becoming while its pages are fetched, and fails the read as soon as the final
// response is expected to exceed the configured limits.
//
// It is not safe for concurrent use.
type ResponseBudget struct {
	label       string
	maxBytes    int64
	maxMB       int
	seenItems   int64
	seenBytes   int64
	sampleItems int64
	sampleBytes int64
}

// NewResponseBudget creates a budget for a read of label records (for example
// "Device"). maxResponseMB caps the estimated encoded response size in MiB, and
// a value of zero or less selects DefaultMaxResponseMB.
func NewResponseBudget(label string, maxResponseMB int) *ResponseBudget {
	if maxResponseMB <= 0 {
		maxResponseMB = DefaultMaxResponseMB
	}
	return &ResponseBudget{
		label:    label,
		maxBytes: int64(maxResponseMB) * bytesPerMB,
		maxMB:    maxResponseMB,
	}
}

// CheckPage adds one fetched page to the running totals and fails when the
// response is, or is projected to become, larger than max_response_mb.
//
// The bytes accumulated so far are always checked. When the API reported a
// total, the cumulative average size per item is also projected over the whole
// result, but only once enough items have been seen for the average to be
// representative.
func (b *ResponseBudget) CheckPage(pageItems []interface{}, attrs map[string]*schema.Schema, total int32, totalKnown bool) error {
	b.seenItems += int64(len(pageItems))
	b.seenBytes += EstimateEncodedSize(pageItems, attrs)

	if b.seenBytes > b.maxBytes {
		return &ResponseTooLargeError{Message: fmt.Sprintf(
			"the %d %s records fetched so far already need ~%d MB, which exceeds max_response_mb=%d (gRPC limit %d MB). %s",
			b.seenItems, b.label, b.seenBytes/bytesPerMB, b.maxMB, MaxResponseMB, responseTooLargeAdvice)}
	}
	if !totalKnown || b.seenItems == 0 {
		return nil
	}
	enough := int64(total)
	if enough > projectionMinItems {
		enough = projectionMinItems
	}
	if b.seenItems < enough {
		return nil
	}
	return b.checkProjection(b.seenBytes, b.seenItems, total)
}

// checkProjection fails when bytes over items, scaled to total items, would
// exceed the limit.
func (b *ResponseBudget) checkProjection(bytes, items int64, total int32) error {
	if items == 0 {
		return nil
	}
	projected := bytes / items * int64(total)
	if projected > b.maxBytes {
		return &ResponseTooLargeError{Message: fmt.Sprintf(
			"matched %d %s records, projected response ~%d MB exceeds max_response_mb=%d (gRPC limit %d MB). %s",
			total, b.label, projected/bytesPerMB, b.maxMB, MaxResponseMB, responseTooLargeAdvice)}
	}
	return nil
}

// ShouldSample reports whether sampled pre-flight pages are worth fetching. It
// must be called after CheckPage for the first page. It is true only for reads
// of more than sampleMinPages pages whose first-page projection already reaches
// sampleTriggerPercent of the limit, so small or light reads skip sampling.
func (b *ResponseBudget) ShouldSample(total, pageSize int32) bool {
	if pageSize <= 0 || b.seenItems == 0 {
		return false
	}
	pages := (int64(total) + int64(pageSize) - 1) / int64(pageSize)
	if pages <= sampleMinPages {
		return false
	}
	projected := b.seenBytes / b.seenItems * int64(total)
	return projected*100 >= b.maxBytes*sampleTriggerPercent
}

// AddSample records a sampled page. Sampled pages are tracked apart from the
// pages consumed by the main loop, so a cached sample that is later consumed
// is not counted twice by CheckPage.
func (b *ResponseBudget) AddSample(pageItems []interface{}, attrs map[string]*schema.Schema) {
	b.sampleItems += int64(len(pageItems))
	b.sampleBytes += EstimateEncodedSize(pageItems, attrs)
}

// CheckSamples projects the item-weighted mean size across the first page and
// every sampled page over total items, and fails when it exceeds the limit.
func (b *ResponseBudget) CheckSamples(total int32) error {
	return b.checkProjection(b.seenBytes+b.sampleBytes, b.seenItems+b.sampleItems, total)
}

// SampleOffsets returns the page-aligned offsets, excluding 0, at which a
// pre-flight sample is taken: 20, 40, 60, and 80 percent of the way through the
// result plus the last page. Duplicates are removed and the offsets are
// ascending. It returns nil when there is nothing beyond the first page.
func SampleOffsets(total, pageSize int32) []int32 {
	if total <= 0 || pageSize <= 0 || total <= pageSize {
		return nil
	}
	candidates := make([]int32, 0, 5)
	for _, percent := range []int64{20, 40, 60, 80} {
		position := int64(total) * percent / 100
		candidates = append(candidates, int32(position/int64(pageSize))*pageSize)
	}
	candidates = append(candidates, ((total-1)/pageSize)*pageSize)

	seen := make(map[int32]bool, len(candidates))
	offsets := make([]int32, 0, len(candidates))
	for _, offset := range candidates {
		if offset <= 0 || offset >= total || seen[offset] {
			continue
		}
		seen[offset] = true
		offsets = append(offsets, offset)
	}
	sort.Slice(offsets, func(i, j int) bool { return offsets[i] < offsets[j] })
	return offsets
}

// ListPage is one fetched and converted page of a plural data source read.
type ListPage struct {
	// Items are the page's items, already converted to the item schema.
	Items []interface{}
	// Total is the match count reported by the API; meaningful only when
	// TotalKnown is true.
	Total int32
	// TotalKnown is false when the API did not report a total.
	TotalKnown bool
}

// PageCache keeps pages that were fetched ahead of the main paging loop, keyed
// by offset, so that the loop can reuse them instead of calling the API again.
type PageCache struct {
	pages map[int32]cachedPage
}

// cachedPage is a ListPage together with the page size it was requested with.
type cachedPage struct {
	size int32
	page ListPage
}

// NewPageCache creates an empty PageCache.
func NewPageCache() *PageCache {
	return &PageCache{pages: map[int32]cachedPage{}}
}

// Put stores the page fetched at offset with the requested size.
func (c *PageCache) Put(offset, size int32, page ListPage) {
	c.pages[offset] = cachedPage{size: size, page: page}
}

// Get returns the page cached for exactly this offset and size. A page cached
// with a different size is a miss.
func (c *PageCache) Get(offset, size int32) (ListPage, bool) {
	cached, ok := c.pages[offset]
	if !ok || cached.size != size {
		return ListPage{}, false
	}
	return cached.page, true
}

// CollectListPages fetches every page of a plural data source read through
// fetch and returns all converted items together with the reported total,
// stopping early with a *ResponseTooLargeError when budget says the response
// would not fit.
//
// For big reads it also fetches a few pages spread across the result right
// after the first page (see SampleOffsets), so heavy items located late in the
// result are noticed before most pages have been fetched. Those pages are
// cached and reused by the main loop. The per-page checks stay active as a
// backstop.
//
// fetch must request exactly one page. attrs is the item schema, which is used
// to estimate each page's encoded size.
func CollectListPages(budget *ResponseBudget, attrs map[string]*schema.Schema, pageSize int32, fetch func(offset, size int32) (ListPage, error)) ([]interface{}, int32, error) {
	cache := NewPageCache()
	var all []interface{}
	var total int32
	first := true

	err := FetchAllPages(pageSize, func(offset, size int32) (int, int32, error) {
		page, cached := cache.Get(offset, size)
		if !cached {
			var err error
			if page, err = fetch(offset, size); err != nil {
				return 0, 0, err
			}
		}
		all = append(all, page.Items...)
		if err := budget.CheckPage(page.Items, attrs, page.Total, page.TotalKnown); err != nil {
			return 0, 0, err
		}

		if first {
			first = false
			if page.TotalKnown && budget.ShouldSample(page.Total, size) {
				for _, sampleOffset := range SampleOffsets(page.Total, size) {
					sample, err := fetch(sampleOffset, size)
					if err != nil {
						return 0, 0, err
					}
					cache.Put(sampleOffset, size, sample)
					budget.AddSample(sample.Items, attrs)
				}
				if err := budget.CheckSamples(page.Total); err != nil {
					return 0, 0, err
				}
			}
		}

		// FetchAllPages stops once the running count reaches the reported total.
		// When the API omits total, a short page is the end and a full page must
		// keep going, so report one past the count collected so far.
		reported := total
		switch {
		case page.TotalKnown:
			total = page.Total
			reported = total
		case len(page.Items) == 0 || int32(len(page.Items)) < size:
			total = int32(len(all))
			reported = total
		default:
			reported = int32(len(all)) + 1
		}
		return len(page.Items), reported, nil
	})
	if err != nil {
		return nil, 0, err
	}
	return all, total, nil
}
