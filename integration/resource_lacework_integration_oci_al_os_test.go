package integration

import (
	"os"
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/lacework/go-sdk/v2/api"
	"github.com/stretchr/testify/assert"
)

// TestIntegrationOciAlOs applies integration terraform:
// => '../examples/resource_lacework_integration_oci_al_os'
//
// It uses the go-sdk to verify the created integration,
// applies an update with new integration name and destroys it.
//
// Creating the integration needs the audit log resources of the Lacework OCI
// audit log Terraform module in the tenancy of OCI_CREDENTIALS, and the
// oci-al-os feature flag on for the Lacework account. The test is skipped
// unless OCI_AL_OS_COMPARTMENT_ID and OCI_AL_OS_RESOURCE_NAME point at those
// resources (the module's compartment_ocid and resource_name outputs).
func TestIntegrationOciAlOs(t *testing.T) {
	compartmentID := os.Getenv("OCI_AL_OS_COMPARTMENT_ID")
	resourceName := os.Getenv("OCI_AL_OS_RESOURCE_NAME")
	if compartmentID == "" || resourceName == "" {
		t.Skip("set OCI_AL_OS_COMPARTMENT_ID and OCI_AL_OS_RESOURCE_NAME to run the OCI audit log integration test")
	}

	ociCreds, err := ociLoadDefaultCredentials()
	if assert.Nil(t, err, "this test requires you to set OCI_CREDENTIALS environment variable") {
		vars := func(name string) map[string]interface{} {
			return map[string]interface{}{
				"name":           name,
				"fingerprint":    ociCreds.Fingerprint,
				"home_region":    ociCreds.Region,
				"tenant_id":      ociCreds.TenacyID,
				"tenant_name":    ociCreds.TenacyName,
				"user_ocid":      ociCreds.User,
				"compartment_id": compartmentID,
				"resource_name":  resourceName,
			}
		}
		terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
			TerraformDir: "../examples/resource_lacework_integration_oci_al_os",
			Vars:         vars("OciAlOs_created_by_terraform"),
			EnvVars: map[string]string{
				"TF_VAR_private_key": ociCreds.PrivateKey,
			},
		})
		defer terraform.Destroy(t, terraformOptions)

		// Create new OciAlOs Integration
		create := terraform.InitAndApplyAndIdempotent(t, terraformOptions)
		createData := getOciAlOsResponse(t, create)
		actualName := terraform.Output(t, terraformOptions, "name")
		assert.Equal(
			t,
			"OciAlOs_created_by_terraform",
			GetCloudAccountIntegrationName(create),
		)
		assert.Equal(t, "OciAlOs_created_by_terraform", createData.Data.Name)
		assert.Equal(t, "OciAlOs", createData.Data.Type)
		assert.Equal(t, compartmentID, createData.Data.Data.CompartmentID)
		assert.Equal(t, resourceName, createData.Data.Data.ResourceName)
		assert.Equal(t, "OciAlOs_created_by_terraform", actualName)

		// Update OciAlOs Integration
		terraformOptions.Vars = vars("OciAlOs_updated_by_terraform")

		update := terraform.ApplyAndIdempotent(t, terraformOptions)
		updateData := getOciAlOsResponse(t, update)
		actualName = terraform.Output(t, terraformOptions, "name")
		assert.Equal(
			t,
			"OciAlOs_updated_by_terraform",
			GetCloudAccountIntegrationName(update),
		)
		assert.Equal(t, "OciAlOs_updated_by_terraform", updateData.Data.Name)
		assert.Equal(t, "OciAlOs_updated_by_terraform", actualName)
	}
}

func getOciAlOsResponse(t *testing.T, result string) api.OciAlOsIntegrationResponse {
	response, err := LwClient.V2.CloudAccounts.GetOciAlOs(GetIDFromTerraResults(result))
	assert.Nil(t, err)
	return response
}
