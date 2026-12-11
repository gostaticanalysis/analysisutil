//go:build go1.22
// +build go1.22

package analysisutil_test

import (
	"go/token"
	"go/types"
	"testing"

	"github.com/gostaticanalysis/analysisutil"
)

func TestAliasMembers(t *testing.T) {
	pkg := types.NewPackage("example.org/p", "p")
	field := types.NewField(token.NoPos, pkg, "Field", types.Typ[types.Int], false)
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Original", nil), types.NewStruct([]*types.Var{field}, nil), nil)
	method := types.NewFunc(token.NoPos, pkg, "Method", types.NewSignature(types.NewVar(token.NoPos, pkg, "", named), nil, nil, false))
	named.AddMethod(method)
	alias := types.NewAlias(types.NewTypeName(token.NoPos, pkg, "Alias", nil), named)
	chain := types.NewAlias(types.NewTypeName(token.NoPos, pkg, "Chain", nil), alias)
	pointer := types.NewAlias(types.NewTypeName(token.NoPos, pkg, "Pointer", nil), types.NewPointer(alias))
	for name, typ := range map[string]types.Type{
		"named":            named,
		"alias":            alias,
		"chain":            chain,
		"alias to pointer": pointer,
		"pointer to alias": types.NewPointer(alias),
	} {
		t.Run(name, func(t *testing.T) {
			if got := analysisutil.MethodOf(typ, "Method"); got != method {
				t.Errorf("MethodOf = %v, want %v", got, method)
			}
			if got := analysisutil.MethodOf(typ, "Missing"); got != nil {
				t.Errorf("MethodOf missing method = %v, want nil", got)
			}
			if i, got := analysisutil.Field(typ, "Field"); i != 0 || got != field {
				t.Errorf("Field = (%d, %v), want (0, %v)", i, got, field)
			}
			if i, got := analysisutil.Field(typ, "Missing"); i != -1 || got != nil {
				t.Errorf("Field missing field = (%d, %v), want (-1, nil)", i, got)
			}
		})
	}
}
