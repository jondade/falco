package variable

import (
	"fmt"

	"github.com/pkg/errors"
	"github.com/ysugimoto/falco/v2/interpreter/value"
)

// LocalVariables holds the user defined variables of the running subroutine.
// Variables declared with "declare local" live in the subroutine scope, variables
// declared with "declare block" live in the innermost block scope and are dropped
// when that block ends.
type LocalVariables struct {
	subroutine map[string]value.Value
	blocks     []map[string]value.Value
}

func (v *LocalVariables) Declare(name, valueType string) error {
	val, err := value.Create(value.Type(valueType))
	if err != nil {
		return err
	}
	v.subroutineScope()[name] = val
	return nil
}

// DeclareBlockScoped declares a variable which is dropped when the innermost block
// ends. Outside of any block it behaves like Declare.
func (v *LocalVariables) DeclareBlockScoped(name, valueType string) error {
	val, err := value.Create(value.Type(valueType))
	if err != nil {
		return err
	}
	if len(v.blocks) == 0 {
		v.subroutineScope()[name] = val
		return nil
	}
	v.blocks[len(v.blocks)-1][name] = val
	return nil
}

// Bind sets a value without any declaration, used for subroutine parameters.
func (v *LocalVariables) Bind(name string, val value.Value) {
	v.subroutineScope()[name] = val
}

// PushScope starts a new block scope, entered on the opening brace of a block.
func (v *LocalVariables) PushScope() {
	v.blocks = append(v.blocks, map[string]value.Value{})
}

// PopScope drops the variables declared with "declare block" in the ending block.
func (v *LocalVariables) PopScope() {
	if len(v.blocks) > 0 {
		v.blocks = v.blocks[:len(v.blocks)-1]
	}
}

func (v *LocalVariables) Get(name string) (value.Value, error) {
	if val, ok := v.lookup(name); ok {
		return val, nil
	}
	return value.Null, errors.WithStack(fmt.Errorf(
		"undefined variable %s", name,
	))
}

func (v *LocalVariables) Set(name, operator string, val value.Value) error {
	left, ok := v.lookup(name)
	if !ok {
		return errors.WithStack(fmt.Errorf(
			"undefined variable %s", name,
		))
	}
	if err := doAssign(left, operator, val); err != nil {
		return errors.WithStack(fmt.Errorf(
			"failed to assign value to %s, %w", name, err,
		))
	}

	// On local STRING variable assignment, always set notset to false even assign value is notset
	if str, ok := left.(*value.String); ok {
		str.IsNotSet = false
	}
	return nil
}

func (v *LocalVariables) Add(name string, val value.Value) error {
	return errors.WithStack(fmt.Errorf(
		"cannot add any value into local variable",
	))
}

func (v *LocalVariables) Unset(name string) error {
	return errors.WithStack(fmt.Errorf(
		"cannot unset local variable %s", name,
	))
}

// lookup finds a variable from the innermost block scope out to the subroutine scope.
func (v *LocalVariables) lookup(name string) (value.Value, bool) {
	for i := len(v.blocks) - 1; i >= 0; i-- {
		if val, ok := v.blocks[i][name]; ok {
			return val, true
		}
	}
	val, ok := v.subroutine[name]
	return val, ok
}

func (v *LocalVariables) subroutineScope() map[string]value.Value {
	if v.subroutine == nil {
		v.subroutine = map[string]value.Value{}
	}
	return v.subroutine
}
