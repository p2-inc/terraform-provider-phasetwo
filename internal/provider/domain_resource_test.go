package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/p2-inc/terraform-provider-phasetwo/internal/client"
)

func TestApplyValidationValidationRecordsRequired(t *testing.T) {
	yes, no := true, false
	cases := []struct {
		name string
		api  *bool
		want bool
	}{
		{"true", &yes, true},
		{"false", &no, false},
		{"missing, from an API that predates the field", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var m clusterDomainModel
			(&clusterDomainResource{}).applyValidation(&m, &client.CustomerDomainValidation{
				Domain: client.CustomerDomain{ValidationRecordsRequired: tc.api},
			})
			if m.ValidationRecordsRequired.IsNull() || m.ValidationRecordsRequired.IsUnknown() {
				t.Fatalf("validation_records_required is %s, want a known value", m.ValidationRecordsRequired)
			}
			if got := m.ValidationRecordsRequired.ValueBool(); got != tc.want {
				t.Errorf("validation_records_required = %v, want %v", got, tc.want)
			}
			if m.DomainRecords.IsNull() || m.DomainRecords.IsUnknown() || len(m.DomainRecords.Elements()) != 0 {
				t.Errorf("domain_records = %#v, want an empty list", m.DomainRecords)
			}
		})
	}
}

// A computed domain_records is unknown in the plan of a new domain; Create must still be able to
// read that plan into the model.
func TestClusterDomainPlanWithUnknownDomainRecords(t *testing.T) {
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	(&clusterDomainResource{}).Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", schemaResp.Diagnostics)
	}
	s := schemaResp.Schema
	objType := s.Type().TerraformType(ctx).(tftypes.Object)

	values := map[string]tftypes.Value{}
	for name, typ := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, tftypes.UnknownValue)
	}
	values["cluster_id"] = tftypes.NewValue(tftypes.String, "cluster-1")
	values["host"] = tftypes.NewValue(tftypes.String, "login.example.com")
	values["wait_for_certificate"] = tftypes.NewValue(tftypes.Bool, false)
	values["timeouts"] = tftypes.NewValue(objType.AttributeTypes["timeouts"], nil)

	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(objType, values)}
	var m clusterDomainModel
	if diags := plan.Get(ctx, &m); diags.HasError() {
		t.Fatalf("reading the plan into the model: %v", diags)
	}
	if !m.DomainRecords.IsUnknown() {
		t.Errorf("domain_records = %s, want unknown", m.DomainRecords)
	}
}
