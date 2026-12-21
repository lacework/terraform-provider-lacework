package lacework

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/lacework/go-sdk/v2/api"
	"github.com/stretchr/testify/assert"
)

func TestFlattenPolicyExceptionConstraints(t *testing.T) {
	// the API returns each constraint as it was sent. A direct API call can
	// send a number or a boolean in a pair, a single value, and the name
	// values for the value of a pair. Read must not fail on a value that is
	// not a string
	decoder := json.NewDecoder(strings.NewReader(`{"data": {"constraints": [
		{"fieldKey": "accountIds", "fieldValues": ["222222222222", "111111111111"]},
		{"fieldKey": "resourceNames", "fieldValues": [1234567, true]},
		{"fieldKey": "resourceTags", "fieldValues": [
			{"key": "team", "value": ["a", 1, 111111111111, 1.5, true]},
			{"key": "owner", "values": ["b"]},
			{"key": "env", "value": "dev"},
			{"key": "cost", "value": 1234567}
		]}
	]}}`))
	// the SDK decodes each response with UseNumber
	decoder.UseNumber()
	var response api.PolicyExceptionResponse
	assert.Nil(t, decoder.Decode(&response))

	// the state has the pair env in the deprecated field_value_map
	d := schema.TestResourceDataRaw(t, resourceLaceworkPolicyException().Schema, map[string]any{
		"constraint": []any{
			map[string]any{
				"field_key":       "resourceTags",
				"field_value_map": []any{map[string]any{"key": "env", "value": "prod"}},
			},
		},
	})
	fieldValueMapKeys := policyExceptionFieldValueMapKeys(d)
	assert.Equal(t, map[[2]string]bool{{"resourceTags", "env"}: true}, fieldValueMapKeys)
	assert.Nil(t, d.Set("constraint", flattenPolicyExceptionConstraints(response.Data.Constraints, fieldValueMapKeys)))

	constraints := map[string]map[string]any{}
	for _, c := range d.Get("constraint").(*schema.Set).List() {
		constraint := c.(map[string]any)
		constraints[constraint["field_key"].(string)] = constraint
	}
	assert.Len(t, constraints, 3)

	assert.Equal(t, []any{"222222222222", "111111111111"}, constraints["accountIds"]["field_values"])
	assert.Equal(t, []any{"1234567", "true"}, constraints["resourceNames"]["field_values"])

	// a list value belongs to field_values_map. A single value stays in the
	// deprecated field_value_map when the state has the pair there (env), and
	// becomes a list of one value when it does not (cost)
	tags := constraints["resourceTags"]
	assert.Empty(t, tags["field_values"])
	assert.ElementsMatch(t,
		[]any{
			map[string]any{"key": "team", "value": []any{"a", "1", "111111111111", "1.5", "true"}},
			map[string]any{"key": "owner", "value": []any{"b"}},
			map[string]any{"key": "cost", "value": []any{"1234567"}},
		},
		tags["field_values_map"].(*schema.Set).List(),
	)
	assert.ElementsMatch(t,
		[]any{map[string]any{"key": "env", "value": "dev"}},
		tags["field_value_map"].(*schema.Set).List(),
	)

	// an import has no state, so no pair goes to field_value_map
	d = schema.TestResourceDataRaw(t, resourceLaceworkPolicyException().Schema, map[string]any{})
	assert.Nil(t, d.Set("constraint",
		flattenPolicyExceptionConstraints(response.Data.Constraints, policyExceptionFieldValueMapKeys(d)),
	))
	for _, c := range d.Get("constraint").(*schema.Set).List() {
		constraint := c.(map[string]any)
		assert.Empty(t, constraint["field_value_map"].(*schema.Set).List())
		if constraint["field_key"] == "resourceTags" {
			assert.Contains(t, constraint["field_values_map"].(*schema.Set).List(),
				map[string]any{"key": "env", "value": []any{"dev"}})
		}
	}
}

func TestImportPolicyExceptionInvalidID(t *testing.T) {
	for _, id := range []string{
		"1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d",
		"/1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d",
		"lacework-global-73/",
		"lacework-global-73/1a2b3c4d/5e6f",
	} {
		t.Run(id, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceLaceworkPolicyException().Schema, map[string]any{})
			d.SetId(id)

			// an ID that is not valid must fail before the API is called
			_, err := importLaceworkPolicyException(context.Background(), d, &api.Client{})
			assert.ErrorContains(t, err, "POLICY_ID/EXCEPTION_ID")
		})
	}
}

func TestImportPolicyExceptionKeepsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	client, err := api.NewClient("test", api.WithURL(srv.URL), api.WithToken("token"))
	assert.Nil(t, err)

	d := schema.TestResourceDataRaw(t, resourceLaceworkPolicyException().Schema, map[string]any{})
	d.SetId("lacework-global-73/1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d")

	// a failure that is not a 404 must show its cause, not "was not found"
	_, err = importLaceworkPolicyException(context.Background(), d, client)
	assert.ErrorContains(t, err, "[401]")
	assert.ErrorContains(t, err, "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d")
	assert.ErrorContains(t, err, "lacework-global-73")
}
