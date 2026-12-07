package provider

import (
	"context"

	"github.com/aztekas/cleura-client-go/pkg/api/cleura"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Refresh from the API while preserving the order of existing named groups.
func refreshWorkerGroups(ctx context.Context, prior types.List, workers []cleura.WorkerUpdateResponse) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	byName := make(map[string]cleura.WorkerUpdateResponse)
	for _, worker := range workers {
		if worker.Name == "" {
			diags.AddError("Invalid worker response", "Cleura returned an unnamed worker group.")
		}
		if _, exists := byName[worker.Name]; exists {
			diags.AddError("Invalid worker response", "Cleura returned duplicate worker group names.")
		}
		byName[worker.Name] = worker
	}
	if diags.HasError() {
		return prior, diags
	}
	ordered := make([]cleura.WorkerUpdateResponse, 0, len(workers))
	for _, value := range prior.Elements() {
		group := attrValuesToWorkerGroupModelV1(value, &diags)
		name := group.WorkerGroupName.ValueString()
		if worker, ok := byName[name]; ok {
			ordered = append(ordered, worker)
			delete(byName, name)
		}
	}
	for _, worker := range workers {
		if _, ok := byName[worker.Name]; ok {
			ordered = append(ordered, worker)
			delete(byName, worker.Name)
		}
	}
	values := make([]attr.Value, 0, len(ordered))
	for _, worker := range ordered {
		value, d := cleuraWorkerToObjectValue(ctx, worker)
		diags.Append(d...)
		values = append(values, value)
	}
	result, d := types.ListValue(types.ObjectType{AttrTypes: workerGroupModelAttrTypesV1()}, values)
	diags.Append(d...)
	return result, diags
}
