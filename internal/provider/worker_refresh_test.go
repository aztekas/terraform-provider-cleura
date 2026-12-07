package provider

import (
	"context"
	"testing"

	"github.com/aztekas/cleura-client-go/pkg/api/cleura"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRefreshWorkerGroups(t *testing.T) {
	ctx := context.Background()
	old := cleura.WorkerUpdateResponse{Name: "group", Minimum: 3, Maximum: 5,
		Machine: cleura.MachineDetails{Type: "b.4c8gb", Image: cleura.ImageDetails{Name: "gardenlinux", Version: "1877.19.0"}},
		Volume:  cleura.VolumeDetails{Size: "50Gi"}, Zones: []string{"az1", "az2", "az3"}}
	obj, d := cleuraWorkerToObjectValue(ctx, old)
	if d.HasError() {
		t.Fatal(d)
	}
	prior, d := types.ListValue(types.ObjectType{AttrTypes: workerGroupModelAttrTypesV1()}, []attr.Value{obj})
	if d.HasError() {
		t.Fatal(d)
	}
	updated := old
	updated.Minimum = 5
	updated.Maximum = 7
	updated.Machine.Image.Version = "1877.28.0"
	extra := updated
	extra.Name = "extra"
	got, d := refreshWorkerGroups(ctx, prior, []cleura.WorkerUpdateResponse{extra, updated})
	if d.HasError() {
		t.Fatal(d)
	}
	groups := attrValuesToWorkerGroupModelSlice(got.Elements(), &d)
	if d.HasError() {
		t.Fatal(d)
	}
	if len(groups) != 2 || groups[0].WorkerGroupName.ValueString() != "group" ||
		groups[0].ImageVersion.ValueString() != "1877.28.0" ||
		groups[0].MinNodes.ValueInt64() != 5 || groups[0].MaxNodes.ValueInt64() != 7 ||
		groups[1].WorkerGroupName.ValueString() != "extra" {
		t.Fatalf("stale values or incorrect ordering: %v", groups)
	}
	removed, d := refreshWorkerGroups(ctx, prior, []cleura.WorkerUpdateResponse{extra})
	if d.HasError() || len(removed.Elements()) != 1 {
		t.Fatalf("removal failed: %v", d)
	}
	remaining := attrValuesToWorkerGroupModelSlice(removed.Elements(), &d)
	if d.HasError() || remaining[0].WorkerGroupName.ValueString() != "extra" {
		t.Fatalf("wrong group retained: %v", remaining)
	}
	empty, d := refreshWorkerGroups(ctx, prior, nil)
	if d.HasError() || empty.IsNull() || empty.IsUnknown() || len(empty.Elements()) != 0 {
		t.Fatalf("empty refresh failed: %v", d)
	}
	_, d = refreshWorkerGroups(ctx, prior, []cleura.WorkerUpdateResponse{updated, updated})
	if !d.HasError() {
		t.Fatal("duplicate worker names accepted")
	}
}

func TestRefreshWorkerGroupsRejectsUnnamedGroup(t *testing.T) {
	prior := types.ListNull(types.ObjectType{AttrTypes: workerGroupModelAttrTypesV1()})
	got, diags := refreshWorkerGroups(context.Background(), prior, []cleura.WorkerUpdateResponse{{Name: ""}})
	if !diags.HasError() || !got.Equal(prior) {
		t.Fatalf("expected error and unchanged state, got %v, %v", got, diags)
	}
}
