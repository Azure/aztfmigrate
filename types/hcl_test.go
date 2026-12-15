package types

import (
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclwrite"
)

func TestReplaceOutputReferencesPreservesLiteralText(t *testing.T) {
	const config = `locals {
  app_id       = azapi_resource.app.output.id
  description  = "Previously managed as azapi_resource.app.output"
  indexed_name = "Name: ${azapi_resource.app["prod"].output.names[0]}"
  other_id     = azapi_resource.app_backup.output.id
}
`
	file, diags := hclwrite.ParseConfig([]byte(config), "test.tf", hcl.InitialPos)
	if diags.HasErrors() {
		t.Fatal(diags)
	}
	block := file.Body().Blocks()[0]

	replacements := outputReplacements([]Output{
		{OldName: "azapi_resource.app", NewName: "azurerm_linux_web_app.app"},
		{OldName: "azapi_resource.app.output", NewName: "azurerm_linux_web_app.app"},
		{OldName: `azapi_resource.app["prod"].output.names.0`, NewName: `azurerm_linux_web_app.app["prod"].name`},
	})
	replaceOutputReferences(block, replacements)

	appID := block.Body().GetAttribute("app_id").Expr().BuildTokens(nil).Bytes()
	if got, want := strings.TrimSpace(string(appID)), "azurerm_linux_web_app.app.id"; got != want {
		t.Errorf("app_id = %q, want %q", got, want)
	}
	description := block.Body().GetAttribute("description").Expr().BuildTokens(nil).Bytes()
	if got, want := strings.TrimSpace(string(description)), `"Previously managed as azapi_resource.app.output"`; got != want {
		t.Errorf("description = %s, want %s", got, want)
	}
	indexedName := block.Body().GetAttribute("indexed_name").Expr().BuildTokens(nil).Bytes()
	if got, want := strings.TrimSpace(string(indexedName)), `"Name: ${azurerm_linux_web_app.app["prod"].name}"`; got != want {
		t.Errorf("indexed_name = %s, want %s", got, want)
	}
	otherID := block.Body().GetAttribute("other_id").Expr().BuildTokens(nil).Bytes()
	if got, want := strings.TrimSpace(string(otherID)), "azapi_resource.app_backup.output.id"; got != want {
		t.Errorf("other_id = %s, want %s", got, want)
	}
}
