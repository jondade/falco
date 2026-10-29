package variable

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/ysugimoto/falco/v2/interpreter/value"
)

func TestTimeValue(t *testing.T) {
	local := LocalVariables{}

	if err := local.Declare("T", "TIME"); err != nil {
		t.Errorf("Failed to declare TIME value")
		return
	}

	v, err := local.Get("T")
	if err != nil {
		t.Errorf("Failed to get TIME value")
		return
	}
	if v.String() != "Thu, 01 Jan 1970 00:00:00 GMT" {
		t.Errorf("Time string value unmatch: expect Thu, 01 Jan 1970 00:00:00 GMT, got %s", v.String())
		return
	}
}

func TestForceNotSetIsFalse(t *testing.T) {
	local := LocalVariables{}

	if err := local.Declare("Foo", "STRING"); err != nil {
		t.Errorf("Failed to declare variable")
		return
	}

	v, err := local.Get("Foo")
	if err != nil {
		t.Errorf("Failed to get variable")
		return
	}
	if diff := cmp.Diff(v, &value.String{IsNotSet: true}); diff != "" {
		t.Errorf("declared value mismatch, diff=%s", diff)
		return
	}

	if err := local.Set("Foo", "=", &value.String{IsNotSet: true}); err != nil {
		t.Errorf("Failed to set variable")
		return
	}

	v, err = local.Get("Foo")
	if err != nil {
		t.Errorf("Failed to get variable")
		return
	}
	if diff := cmp.Diff(v, &value.String{IsNotSet: false}); diff != "" {
		t.Errorf("declared value mismatch, diff=%s", diff)
		return
	}
}

func TestBlockScope(t *testing.T) {
	local := LocalVariables{}

	if err := local.Declare("var.Sub", "STRING"); err != nil {
		t.Fatalf("Failed to declare subroutine scoped variable: %s", err)
	}

	local.PushScope()
	if err := local.DeclareBlockScoped("var.Block", "STRING"); err != nil {
		t.Fatalf("Failed to declare block scoped variable: %s", err)
	}

	// Both scopes are visible inside the block
	if _, err := local.Get("var.Block"); err != nil {
		t.Errorf("Block scoped variable must be visible inside its block: %s", err)
	}
	if _, err := local.Get("var.Sub"); err != nil {
		t.Errorf("Subroutine scoped variable must be visible inside a block: %s", err)
	}

	// A nested block keeps seeing the outer declarations
	local.PushScope()
	if _, err := local.Get("var.Block"); err != nil {
		t.Errorf("Block scoped variable must be visible in a nested block: %s", err)
	}
	local.PopScope()

	local.PopScope()
	if _, err := local.Get("var.Block"); err == nil {
		t.Errorf("Block scoped variable must be dropped when its block ends")
	}
	if _, err := local.Get("var.Sub"); err != nil {
		t.Errorf("Subroutine scoped variable must survive the block: %s", err)
	}
}

func TestDeclareLocalInsideBlockStaysInSubroutineScope(t *testing.T) {
	local := LocalVariables{}

	local.PushScope()
	if err := local.Declare("var.Sub", "STRING"); err != nil {
		t.Fatalf("Failed to declare subroutine scoped variable: %s", err)
	}
	local.PopScope()

	if _, err := local.Get("var.Sub"); err != nil {
		t.Errorf(`"declare local" inside a block must survive the block: %s`, err)
	}
}

func TestBlockScopedDeclarationShadowsOuterVariable(t *testing.T) {
	local := LocalVariables{}

	if err := local.Declare("var.V", "STRING"); err != nil {
		t.Fatalf("Failed to declare subroutine scoped variable: %s", err)
	}
	if err := local.Set("var.V", "=", &value.String{Value: "outer"}); err != nil {
		t.Fatalf("Failed to set subroutine scoped variable: %s", err)
	}

	local.PushScope()
	if err := local.DeclareBlockScoped("var.V", "STRING"); err != nil {
		t.Fatalf("Failed to declare block scoped variable: %s", err)
	}
	if err := local.Set("var.V", "=", &value.String{Value: "inner"}); err != nil {
		t.Fatalf("Failed to set block scoped variable: %s", err)
	}

	v, err := local.Get("var.V")
	if err != nil {
		t.Fatalf("Failed to get variable: %s", err)
	}
	if v.String() != "inner" {
		t.Errorf("Inside the block the value must be inner, got %s", v.String())
	}
	local.PopScope()

	v, err = local.Get("var.V")
	if err != nil {
		t.Fatalf("Failed to get variable: %s", err)
	}
	if v.String() != "outer" {
		t.Errorf("After the block the value must be outer, got %s", v.String())
	}
}
