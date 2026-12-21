package lacework

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/lacework/go-sdk/v2/api"
	"github.com/pkg/errors"
)

func resourceLaceworkPolicyException() *schema.Resource {
	return &schema.Resource{
		Create: resourceLaceworkPolicyExceptionCreate,
		Read:   resourceLaceworkPolicyExceptionRead,
		Update: resourceLaceworkPolicyExceptionUpdate,
		Delete: resourceLaceworkPolicyExceptionDelete,

		Importer: &schema.ResourceImporter{
			StateContext: importLaceworkPolicyException,
		},

		Schema: map[string]*schema.Schema{
			"policy_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The id of the policy the exception is associated",
			},
			"description": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The description of the policy exception",
			},
			"constraint": {
				Type:        schema.TypeSet,
				MinItems:    1,
				Required:    true,
				Description: "The list of constraints",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"field_key": {
							Type:        schema.TypeString,
							Description: "The field key",
							Required:    true,
						},
						"field_values": {
							Type:        schema.TypeList,
							Description: "The field values",
							Optional:    true,
							Elem: &schema.Schema{
								Type: schema.TypeString,
								StateFunc: func(val interface{}) string {
									return strings.TrimSpace(val.(string))
								},
							},
						},
						"field_values_map": {
							Type:        schema.TypeSet,
							Optional:    true,
							Description: "A list of key values pairs to filter the policy exception",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:        schema.TypeString,
										Description: "The values map key",
										Required:    true,
									},
									"value": {
										Type:        schema.TypeList,
										Description: "The values map value list",
										Required:    true,
										Elem: &schema.Schema{
											Type: schema.TypeString,
											StateFunc: func(val interface{}) string {
												return strings.TrimSpace(val.(string))
											},
										},
									},
								},
							},
						},
						"field_value_map": {
							Type:        schema.TypeSet,
							Optional:    true,
							Description: "A list of key value pairs to filter the policy exception",
							Deprecated:  "This attribute is deprecated and has been replaced by `field_values_map`",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:        schema.TypeString,
										Description: "The values map key",
										Required:    true,
									},
									"value": {
										Type:        schema.TypeString,
										Description: "The values map value",
										Required:    true,
									},
								},
							},
						},
					},
				},
			},
			"id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"updated_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"updated_by": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceLaceworkPolicyExceptionCreate(d *schema.ResourceData, meta interface{}) error {
	var (
		lacework = meta.(*api.Client)
		policyID = d.Get("policy_id").(string)
	)

	constraints, err := castSchemaSetToConstraintArray(d, "constraint")
	if err != nil {
		return err
	}
	exception := api.PolicyException{
		Description: d.Get("description").(string),
		Constraints: constraints,
	}

	log.Printf("[INFO] Creating Policy Exception with data:\n%+v\n", exception)
	response, err := lacework.V2.Policy.Exceptions.Create(policyID, exception)
	if err != nil {
		return err
	}

	d.SetId(response.Data.ExceptionID)
	d.Set("updated_time", response.Data.LastUpdateTime)
	d.Set("updated_by", response.Data.LastUpdateUser)

	log.Printf("[INFO] Created Policy Exception with guid %s\n", response.Data.ExceptionID)
	return nil
}

func resourceLaceworkPolicyExceptionRead(d *schema.ResourceData, meta interface{}) error {
	var (
		lacework = meta.(*api.Client)
		response api.PolicyExceptionResponse
	)

	log.Printf("[INFO] Reading Policy with guid %s\n", d.Id())
	err := lacework.V2.Policy.Exceptions.Get(d.Get("policy_id").(string), d.Id(), &response)
	if err != nil {
		return resourceNotFound(d, err)
	}

	d.SetId(response.Data.ExceptionID)
	d.Set("description", response.Data.Description)
	constraints := flattenPolicyExceptionConstraints(response.Data.Constraints, policyExceptionFieldValueMapKeys(d))
	if err := d.Set("constraint", constraints); err != nil {
		return err
	}
	d.Set("updated_time", response.Data.LastUpdateTime)
	d.Set("updated_by", response.Data.LastUpdateUser)

	log.Printf("[INFO] Read Policy Exception with guid %s\n", response.Data.ExceptionID)
	return nil
}

func resourceLaceworkPolicyExceptionUpdate(d *schema.ResourceData, meta interface{}) error {
	var (
		lacework = meta.(*api.Client)
		policyID = d.Get("policy_id").(string)
	)

	constraints, err := castSchemaSetToConstraintArray(d, "constraint")
	if err != nil {
		return err
	}

	exception := api.PolicyException{
		Description: d.Get("description").(string),
		Constraints: constraints,
		ExceptionID: d.Id(),
	}

	log.Printf("[INFO] Updating Policy Exception with data:\n%+v\n", exception)
	response, err := lacework.V2.Policy.Exceptions.Update(policyID, exception)
	if err != nil {
		return err
	}

	d.SetId(response.Data.ExceptionID)
	d.Set("updated_time", response.Data.LastUpdateTime)
	d.Set("updated_by", response.Data.LastUpdateUser)

	log.Printf("[INFO] Updated Policy Exception with guid %s\n", response.Data.ExceptionID)
	return nil
}

func resourceLaceworkPolicyExceptionDelete(d *schema.ResourceData, meta interface{}) error {
	lacework := meta.(*api.Client)

	log.Printf("[INFO] Deleting Policy with guid %s\n", d.Id())
	err := lacework.V2.Policy.Exceptions.Delete(d.Get("policy_id").(string), d.Id())
	if err != nil {
		return err
	}

	log.Printf("[INFO] Deleted Policy Exception with guid %s\n", d.Id())
	return nil
}

func importLaceworkPolicyException(_ context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	var response api.PolicyExceptionResponse
	lacework := meta.(*api.Client)

	// the API needs the policy to find an exception, so the import ID carries both
	ids := strings.Split(d.Id(), "/")
	if len(ids) != 2 || ids[0] == "" || ids[1] == "" {
		return nil, fmt.Errorf(
			"unable to import Lacework resource. Expected an ID with the format POLICY_ID/EXCEPTION_ID, got '%s'",
			d.Id(),
		)
	}
	policyID, exceptionID := ids[0], ids[1]

	log.Printf("[INFO] Importing Lacework Policy Exception with guid: %s\n", exceptionID)

	err := lacework.V2.Policy.Exceptions.Get(policyID, exceptionID, &response)
	if err != nil {
		// keep the API error, a failure is not always a 404
		return nil, errors.Wrapf(err,
			"unable to import Lacework resource. Failed to get Policy Exception with guid '%s' of policy '%s'",
			exceptionID, policyID,
		)
	}

	d.SetId(response.Data.ExceptionID)
	d.Set("policy_id", policyID)

	log.Printf("[INFO] Policy Exception found with guid: %s\n", response.Data.ExceptionID)
	return []*schema.ResourceData{d}, nil
}

// policyExceptionFieldValueMapKeys returns the pairs that the state has in the
// deprecated field_value_map, as {field key, pair key}
func policyExceptionFieldValueMapKeys(d *schema.ResourceData) map[[2]string]bool {
	keys := map[[2]string]bool{}
	for _, c := range d.Get("constraint").(*schema.Set).List() {
		constraint := c.(map[string]any)
		for _, p := range constraint["field_value_map"].(*schema.Set).List() {
			pair := p.(map[string]any)
			keys[[2]string{constraint["field_key"].(string), pair["key"].(string)}] = true
		}
	}
	return keys
}

// flattenPolicyExceptionConstraints turns the constraints of the API into the
// shape of the constraint schema. fieldValueMapKeys has the pairs that stay in
// the deprecated field_value_map
func flattenPolicyExceptionConstraints(
	constraints []api.PolicyExceptionConstraint, fieldValueMapKeys map[[2]string]bool,
) []map[string]any {
	flattened := make([]map[string]any, len(constraints))
	for i, constraint := range constraints {
		var fieldValues, fieldValueMap, fieldValuesMap []any
		for _, fieldValue := range constraint.FieldValues {
			pair, ok := fieldValue.(map[string]any)
			if !ok {
				fieldValues = append(fieldValues, policyExceptionValueToString(fieldValue))
				continue
			}

			// the API also accepts the name values for the value of a pair
			value := pair["value"]
			if value == nil {
				value = pair["values"]
			}

			// the API returns the value of a key value pair as it was sent: a
			// list from field_values_map, a single value from field_value_map
			key := policyExceptionValueToString(pair["key"])
			values, ok := value.([]any)
			if !ok {
				if fieldValueMapKeys[[2]string{constraint.FieldKey, key}] {
					fieldValueMap = append(fieldValueMap, map[string]any{
						"key":   key,
						"value": policyExceptionValueToString(value),
					})
					continue
				}
				// a single value that the state does not have in field_value_map
				// (an import, or a pair made outside Terraform) becomes a list of
				// one value. Terraform does not write a deprecated argument to a
				// generated configuration, so the pair would not be in it
				values = []any{value}
			}

			valueList := make([]any, len(values))
			for j, v := range values {
				valueList[j] = policyExceptionValueToString(v)
			}
			fieldValuesMap = append(fieldValuesMap, map[string]any{
				"key":   key,
				"value": valueList,
			})
		}

		flattened[i] = map[string]any{
			"field_key":        constraint.FieldKey,
			"field_values":     fieldValues,
			"field_value_map":  fieldValueMap,
			"field_values_map": fieldValuesMap,
		}
	}
	return flattened
}

// policyExceptionValueToString turns a value of the API into a string. The API
// also stores numbers and booleans in a key value pair, the schema only has
// strings
func policyExceptionValueToString(value any) string {
	if value == nil {
		return ""
	}
	// the SDK decodes a number as a json.Number, which prints as it was sent
	return fmt.Sprint(value)
}

func castSchemaSetToConstraintArray(d *schema.ResourceData, attr string) (constraints []api.PolicyExceptionConstraint, err error) {
	var (
		list []any
	)

	if d.Get(attr) == nil {
		return nil, errors.Errorf("attribute %s not found", attr)
	}

	list = d.Get(attr).(*schema.Set).List()
	for _, item := range list {
		iMap, ok := item.(map[string]interface{})
		if !ok {
			log.Printf("[WARN] unable to cast constraint %v", item)
			continue
		}

		val := sanitizeConstraintKeys(iMap)
		if _, ok := val["fieldValues"]; ok {
			delete(val, "fieldvalues")
		}

		v, err := json.Marshal(val)
		if err != nil {
			return nil, errors.New("failed to marshall constraint attribute")
		}
		var t api.PolicyExceptionConstraint
		err = json.Unmarshal(v, &t)
		if err != nil {
			return nil, errors.New("failed to unmarshall constraint attribute")
		}
		constraints = append(constraints, t)
	}
	return
}

func sanitizeConstraintKeys(itemMap map[string]any) map[string]any {
	var newMap = make(map[string]any)
	var constraintMapList []any
	for k, v := range itemMap {
		if k == "field_value_map" || k == "field_values_map" {
			list := v.(*schema.Set).List()
			if len(list) > 0 {
				constraintMapList = append(constraintMapList, list...)
				newMap["fieldValues"] = constraintMapList
				continue
			}
		}
		newKey := strings.Replace(k, "_", "", -1)
		if newKey != "fieldvaluemap" && newKey != "fieldvaluesmap" {
			newMap[newKey] = v
		}
	}
	return newMap
}
