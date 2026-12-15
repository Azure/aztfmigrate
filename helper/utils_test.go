package helper

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

func TestToHclSearchReplacePreservesWindowsPath(t *testing.T) {
	const scriptPath = `C:\temp\new`
	input := map[string]interface{}{
		"script_path": scriptPath,
		"location":    "eastus",
	}
	generated, found := ToHclSearchReplace(input, []string{"eastus"}, []string{"var.location"})
	if !found {
		t.Fatal("expected the location reference to be substituted")
	}

	expr, diags := hclsyntax.ParseExpression([]byte(generated), "test.tf", hcl.InitialPos)
	if diags.HasErrors() {
		t.Fatalf("generated invalid HCL %q: %s", generated, diags)
	}
	value, diags := expr.Value(&hcl.EvalContext{
		Variables: map[string]cty.Value{
			"var": cty.ObjectVal(map[string]cty.Value{"location": cty.StringVal("westus")}),
		},
	})
	if diags.HasErrors() {
		t.Fatalf("could not evaluate generated HCL: %s", diags)
	}
	if got := value.GetAttr("location").AsString(); got != "westus" {
		t.Errorf("location = %q, want %q from var.location", got, "westus")
	}
	if got := value.GetAttr("script_path").AsString(); got != scriptPath {
		t.Errorf("script_path = %q, want %q", got, scriptPath)
	}
}
