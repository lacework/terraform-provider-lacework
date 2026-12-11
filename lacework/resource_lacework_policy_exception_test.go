package lacework

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/lacework/go-sdk/v2/api"
	"github.com/stretchr/testify/assert"
)

func TestFlattenPolicyExceptionConstraints(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceLaceworkPolicyException().Schema, map[string]any{})

	// as decoded from the API response: values are strings, key value pairs are
	// maps, a number in a list of pair values is a float64
	err := d.Set("constraint", flattenPolicyExceptionConstraints([]api.PolicyExceptionConstraint{
		{FieldKey: "accountIds", FieldValues: []any{"222222222222", "111111111111"}},
		{FieldKey: "resourceTags", FieldValues: []any{
			map[string]any{"key": "team", "value": []any{"a", float64(1)}},
			map[string]any{"key": "env", "value": "dev"},
		}},
	}))
	assert.Nil(t, err)

	constraints := map[string]map[string]any{}
	for _, c := range d.Get("constraint").(*schema.Set).List() {
		constraint := c.(map[string]any)
		constraints[constraint["field_key"].(string)] = constraint
	}
	assert.Len(t, constraints, 2)

	assert.Equal(t, []any{"222222222222", "111111111111"}, constraints["accountIds"]["field_values"])

	// a list value belongs to field_values_map, a string value to the deprecated field_value_map
	tags := constraints["resourceTags"]
	assert.Empty(t, tags["field_values"])
	assert.Equal(t,
		[]any{map[string]any{"key": "team", "value": []any{"a", "1"}}},
		tags["field_values_map"].(*schema.Set).List(),
	)
	assert.Equal(t,
		[]any{map[string]any{"key": "env", "value": "dev"}},
		tags["field_value_map"].(*schema.Set).List(),
	)
}
