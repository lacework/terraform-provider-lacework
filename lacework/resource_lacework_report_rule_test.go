package lacework

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/lacework/go-sdk/v2/api"
	"github.com/stretchr/testify/assert"
)

// Every report argument must turn on its own API notification type and
// nothing else, and reading that API response must turn the same argument on
func TestReportRuleNotificationTypes(t *testing.T) {
	notificationTypes := map[string]string{
		"aws_compliance_reports.cis_s3":            "awsCisS3",
		"aws_compliance_reports.hipaa":             "hipaa",
		"aws_compliance_reports.iso_2700":          "iso2700",
		"aws_compliance_reports.nist_800_53_rev4":  "nist800-53Rev4",
		"aws_compliance_reports.nist_800_171_rev2": "nist800-171Rev2",
		"aws_compliance_reports.pci":               "pci",
		"aws_compliance_reports.soc":               "soc",
		"aws_compliance_reports.soc_rev2":          "awsSocRev2",

		"gcp_compliance_reports.cis":        "gcpCis",
		"gcp_compliance_reports.hipaa":      "gcpHipaa",
		"gcp_compliance_reports.hipaa_rev2": "gcpHipaaRev2",
		"gcp_compliance_reports.iso_27001":  "gcpIso27001",
		"gcp_compliance_reports.cis_12":     "gcpCis12",
		"gcp_compliance_reports.k8s":        "gcpK8s",
		"gcp_compliance_reports.pci":        "gcpPci",
		"gcp_compliance_reports.pci_rev2":   "gcpPciRev2",
		"gcp_compliance_reports.soc":        "gcpSoc",
		"gcp_compliance_reports.soc_rev2":   "gcpSocRev2",

		"azure_compliance_reports.cis":     "azureCis",
		"azure_compliance_reports.cis_131": "azureCis131",
		"azure_compliance_reports.pci":     "azurePci",
		"azure_compliance_reports.soc":     "azureSoc",

		"daily_compliance_reports.host_security":               "agentEvents",
		"daily_compliance_reports.openshift_compliance":        "openShiftCompliance",
		"daily_compliance_reports.openshift_compliance_events": "openShiftComplianceEvents",
		"daily_compliance_reports.platform":                    "platformEvents",
		"daily_compliance_reports.aws_cloudtrail":              "awsCloudtrailEvents",
		"daily_compliance_reports.aws_compliance":              "awsComplianceEvents",
		"daily_compliance_reports.azure_compliance":            "azureComplianceEvents",
		"daily_compliance_reports.azure_activity_log":          "azureActivityLogEvents",
		"daily_compliance_reports.gcp_audit_trail":             "gcpAuditTrailEvents",
		"daily_compliance_reports.gcp_compliance":              "gcpComplianceEvents",
	}

	for argument, notificationType := range notificationTypes {
		t.Run(argument, func(t *testing.T) {
			block, flag, _ := strings.Cut(argument, ".")

			d := schema.TestResourceDataRaw(t, resourceLaceworkReportRule().Schema, map[string]any{
				block: []any{map[string]any{flag: true}},
			})
			notifications, err := api.NewReportRuleNotificationTypes(getReportRuleNotifications(d))
			assert.Nil(t, err)

			sent := map[string]bool{}
			body, err := json.Marshal(notifications)
			assert.Nil(t, err)
			assert.Nil(t, json.Unmarshal(body, &sent))
			for name, turnedOn := range sent {
				assert.Equal(t, name == notificationType, turnedOn, name)
			}

			// only the block with a report that is turned on is read into an empty state
			read := schema.TestResourceDataRaw(t, resourceLaceworkReportRule().Schema, map[string]any{})
			assert.Nil(t, setNotificationTypes(read, notifications))
			for readArgument := range notificationTypes {
				readBlock, readFlag, _ := strings.Cut(readArgument, ".")
				assert.Equal(t, readArgument == argument, read.Get(readBlock+".0."+readFlag), readArgument)
				if readBlock != block {
					assert.Empty(t, read.Get(readBlock), readBlock)
				}
			}
		})
	}

	// a block that is in the state is read when all of its reports are turned off
	d := schema.TestResourceDataRaw(t, resourceLaceworkReportRule().Schema, map[string]any{
		"aws_compliance_reports": []any{map[string]any{"pci": true}},
	})
	assert.Nil(t, setNotificationTypes(d, api.ReportRuleNotificationTypes{}))
	assert.Len(t, d.Get("aws_compliance_reports"), 1)
	assert.Equal(t, false, d.Get("aws_compliance_reports.0.pci"))
}
