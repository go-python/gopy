// Copyright 2015-present, The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package bind

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestCallbackTrampolines(t *testing.T) {
	t.Parallel()
	cbs := []*callbackSig{
		{params: []callbackParam{{ctype: cbInt64}, {ctype: cbBool}}, ret: &callbackResult{ctype: cbDouble}},
		{},
	}
	for _, tc := range []struct {
		abi  callbackABI
		want string
	}{
		{cffiBackend{}, "static inline double gopy_cb_0(void* f, int64_t a0, uint8_t a1) { return ((double (*)(int64_t, uint8_t))f)(a0, a1); }\n" +
			"static inline void gopy_cb_1(void* f) { ((void (*)(void))f)(); }\n"},
		{pybind11Backend, "extern double gopy_cb_0(int64_t h, int64_t a0, uint8_t a1);\n" +
			"extern void gopy_cb_1(int64_t h);\n"},
	} {
		if got := tc.abi.cbTrampolines(cbs); got != tc.want {
			t.Errorf("%T.cbTrampolines:\ngot:\n%s\nwant:\n%s", tc.abi, got, tc.want)
		}
	}
}

func TestCallbackLit(t *testing.T) {
	t.Parallel()
	full := &callbackSig{
		params: []callbackParam{
			{name: "i", gotyp: "int", ctype: cbInt64, conv: "C.int64_t(i)"},
			{name: "s", gotyp: "string", ctype: cbCString, conv: "_cs", pre: "_cs := C.CString(string(s))\n"},
		},
		ret: &callbackResult{gotyp: "bool", ctype: cbBool},
	}
	empty := &callbackSig{}
	for _, tc := range []struct {
		abi  callbackABI
		cb   *callbackSig
		n    int
		anm  string
		want string
	}{
		{cffiBackend{}, full, 3, "fun", "func(i int, s string) bool {\n" +
			"if !_cbs_fun.enter() {\nreturn bool(false)\n}\ndefer _cbs_fun.leave()\n" +
			"_cs := C.CString(string(s))\n" +
			"return bool(C.gopy_cb_3(_cbfp_fun, C.int64_t(i), _cs) != 0)\n}"},
		{cffiBackend{}, empty, 0, "f", "func() {\n" +
			"if !_cbs_f.enter() {\nreturn\n}\ndefer _cbs_f.leave()\n" +
			"C.gopy_cb_0(_cbfp_f)\n}"},
		{pybind11Backend, full, 3, "fun", "func(i int, s string) bool {\n" +
			"_cs := C.CString(string(s))\n" +
			"return bool(C.gopy_cb_3(C.int64_t(_cbh_fun), C.int64_t(i), _cs) != 0)\n}"},
		{pybind11Backend, empty, 0, "f", "func() {\nC.gopy_cb_0(C.int64_t(_cbh_f))\n}"},
	} {
		got := tc.abi.cbLit(tc.cb, tc.n, tc.anm)
		if got != tc.want {
			t.Errorf("%T.cbLit(%q):\ngot:\n%s\nwant:\n%s", tc.abi, tc.anm, got, tc.want)
		}
		if _, err := parser.ParseExpr(got); err != nil {
			t.Errorf("%T.cbLit(%q) is not a Go expression: %v\n%s", tc.abi, tc.anm, err, got)
		}
	}
}

func TestTrampolineNumbering(t *testing.T) {
	t.Parallel()
	g := &pyGen{}
	intArg := func() *callbackSig { return &callbackSig{params: []callbackParam{{ctype: cbInt64}}} }
	noArg := &callbackSig{}
	for i, tc := range []struct {
		cb   *callbackSig
		want int
	}{
		{intArg(), 0},
		{noArg, 1},
		{intArg(), 0}, // a distinct callbackSig of the same shape shares its trampoline
		{&callbackSig{ret: &callbackResult{ctype: cbInt64}}, 2},
		{noArg, 1},
	} {
		if got := g.trampoline(tc.cb); got != tc.want {
			t.Errorf("call %d: trampoline(%s) = %d, want %d", i, tc.cb.pyType(), got, tc.want)
		}
	}
	if len(g.cbs) != 3 {
		t.Errorf("len(g.cbs) = %d, want 3", len(g.cbs))
	}
}

func TestCbCType(t *testing.T) {
	t.Parallel()
	// String is what each plain-C build.py parses, so it must not change.
	for _, tc := range []struct {
		t      cbCType
		str, c string
		kinds  []types.BasicKind
	}{
		{cbInt64, "int64_t", "int64_t", []types.BasicKind{types.Int, types.Int8, types.Int64}},
		{cbUint64, "uint64_t", "uint64_t", []types.BasicKind{types.Uint, types.Uint8, types.Uintptr}},
		{cbDouble, "double", "double", []types.BasicKind{types.Float32, types.Float64}},
		{cbBool, "bool", "uint8_t", []types.BasicKind{types.Bool}},
		{cbCString, "char*", "char*", []types.BasicKind{types.String}},
	} {
		if got := tc.t.String(); got != tc.str {
			t.Errorf("%d.String() = %q, want %q", uint8(tc.t), got, tc.str)
		}
		if got := tc.t.c(); got != tc.c {
			t.Errorf("%s.c() = %q, want %q", tc.t, got, tc.c)
		}
		for _, k := range tc.kinds {
			if got, ok := callbackBasicCType(k); !ok || got != tc.t {
				t.Errorf("callbackBasicCType(%v) = %s, %v; want %s", k, got, ok, tc.t)
			}
		}
	}
	for _, k := range []types.BasicKind{types.Complex64, types.Complex128, types.UnsafePointer} {
		if got, ok := callbackBasicCType(k); ok {
			t.Errorf("callbackBasicCType(%v) = %s, want none", k, got)
		}
	}
	if got := cbCType(0).String(); got != "cbCType(0)" {
		t.Errorf("zero cbCType.String() = %q", got)
	}
}

// TestPlainCFuncSupported checks which functions a plain-C backend binds,
// and which it skips, for each kind of argument callbackSig rejects, and
// for complex64/128 values, which it binds as two floats.  (A
// callback with two results, or a result that isn't a basic type, never gets
// this far: package loading drops the function, whatever the backend.)
func TestPlainCFuncSupported(t *testing.T) {
	t.Parallel()
	const src = `package cb

func Ok(f func(i int, s string) bool) {}
func NoArgs(f func())                 {}
func Variadic(f func(...int))         {}
func SliceArg(f func([]int))          {}
func ComplexArg(f func(complex128))   {}
func StringResult(f func() string)    {}
func Complex(c complex128)            {}
func ComplexResult() complex128       { return 0 }
`
	want := map[string]bool{
		"Ok":            true,
		"NoArgs":        true,
		"Variadic":      false,
		"SliceArg":      false,
		"ComplexArg":    false,
		"StringResult":  false,
		"Complex":       true,
		"ComplexResult": true,
	}
	p := loadTestPackage(t, src)
	g := &pyGen{}
	got := map[string]bool{}
	for _, f := range p.funcs {
		got[f.GoName()] = plainCShim{}.funcSupported(g, f.sig.Params(), f.sig.Results())
	}
	for name, w := range want {
		if s, ok := got[name]; !ok {
			t.Errorf("%s: not in the package", name)
		} else if s != w {
			t.Errorf("%s: funcSupported = %v, want %v", name, s, w)
		}
	}
}

// loadTestPackage type-checks src, a single-file package with no imports,
// into the symbol table, as gopy's own package loading does.
func loadTestPackage(t *testing.T, src string) *Package {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "cb.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	files := []*ast.File{f}
	tpkg, err := new(types.Config).Check("example.com/cb", fset, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	dpkg, err := doc.NewFromFiles(fset, files, "example.com/cb")
	if err != nil {
		t.Fatal(err)
	}
	ResetPackages()
	t.Cleanup(ResetPackages)
	p, err := NewPackage(tpkg, dpkg)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCallbackLitNoRedeclaration(t *testing.T) {
	const src = `package cb

func Ok(f func(i int, s string) bool)           {}
func ShimNames(f func(C string, unsafe int, _cbs_f int, _cbfp_f int, _cbh_f int)) {}
func StringTemp(f func(s string, _cs int64))     {}
func RenamedStringTemp(f func(char string, _c_char int64)) {}
func IfaceTemp(f func(v interface{}, _cv int64)) {}
func NamedResult(f func(_r int, gopy_r int) int) {}
`
	p := loadTestPackage(t, src)
	g := &pyGen{}
	outer := []string{"C", "unsafe", "_cbs_f", "_cbfp_f", "_cbh_f"}
	seen := 0
	for _, fn := range p.funcs {
		sym := current.symtype(fn.sig.Params()[0].GoType())
		cb := g.callbackSig(sym)
		if cb == nil {
			t.Errorf("%s: callbackSig = nil", fn.GoName())
			continue
		}
		seen++
		for _, abi := range []callbackABI{cffiBackend{}, pybind11Backend} {
			lit := abi.cbLit(cb, 0, "f")
			e, err := parser.ParseExpr(lit)
			if err != nil {
				t.Errorf("%s: %T.cbLit is not a Go expression: %v\n%s", fn.GoName(), abi, err, lit)
				continue
			}
			declared := map[string]bool{}
			for _, nm := range callbackLitDecls(e.(*ast.FuncLit)) {
				if declared[nm] {
					t.Errorf("%s: %T.cbLit declares %s twice:\n%s", fn.GoName(), abi, nm, lit)
				}
				declared[nm] = true
			}
			for _, nm := range outer {
				if declared[nm] {
					t.Errorf("%s: %T.cbLit shadows %s:\n%s", fn.GoName(), abi, nm, lit)
				}
			}
		}
	}
	if seen != 6 {
		t.Errorf("checked %d callbacks, want 6", seen)
	}
}

func callbackLitDecls(lit *ast.FuncLit) []string {
	var names []string
	fields := lit.Type.Params.List
	if lit.Type.Results != nil {
		fields = append(fields, lit.Type.Results.List...)
	}
	for _, f := range fields {
		for _, id := range f.Names {
			names = append(names, id.Name)
		}
	}
	for _, stmt := range lit.Body.List {
		if as, ok := stmt.(*ast.AssignStmt); ok && as.Tok == token.DEFINE {
			for _, lhs := range as.Lhs {
				names = append(names, lhs.(*ast.Ident).Name)
			}
		}
	}
	return names
}

func TestCallbackParamNames(t *testing.T) {
	p := loadTestPackage(t, "package cb\n\nfunc Apply(cb func(i int) int) int { return cb(1) }\n")
	sym := current.symtype(p.funcs[0].sig.Params()[0].GoType())
	g := &pyGen{}
	for _, s := range []plainCShim{{cb: cffiBackend{}}, {cb: pybind11Backend}} {
		goArg, pyArg, ok := s.callbackParam(g, "_cb", "cb", sym)
		if !ok {
			t.Fatalf("%T: callbackParam not ok", s.cb)
		}
		if !strings.HasPrefix(goArg, "_cb ") {
			t.Errorf("%T: goArg = %q, want the Go name _cb", s.cb, goArg)
		}
		if !strings.HasSuffix(pyArg, ", 'cb')") {
			t.Errorf("%T: pyArg = %q, want the Python name cb", s.cb, pyArg)
		}
	}
}

func TestCallbackLitNoShadowing(t *testing.T) {
	srcs := []string{`package gopy_r

type N int
type B bool

func Apply(f func() N) int              { return 0 }
func BoolResult(f func(s string) B)     {}
func Ptr(f func(bfp_f string))          {}
func Handle(f func(bh_f string))        {}
func IfacePtr(f func(bfp_f interface{})) {}
`, `package cb

type N int

func Shadow(f func(cb int) N) int                { return 0 }
func ShadowTemp(f func(s string, _cs int) N) int { return 0 }
`}
	seen := 0
	for _, src := range srcs {
		p := loadTestPackage(t, src)
		g := &pyGen{}
		for _, fn := range p.funcs {
			cb := g.callbackSig(current.symtype(fn.sig.Params()[0].GoType()))
			if cb == nil {
				t.Errorf("%s: callbackSig = nil", fn.GoName())
				continue
			}
			seen++
			for _, abi := range []callbackABI{cffiBackend{}, pybind11Backend} {
				lit := abi.cbLit(cb, 0, "f")
				e, err := parser.ParseExpr(lit)
				if err != nil {
					t.Errorf("%s: %T.cbLit is not a Go expression: %v\n%s", fn.GoName(), abi, err, lit)
					continue
				}
				fl := e.(*ast.FuncLit)
				outer := map[string]bool{"_cbs_f": true, "_cbfp_f": true, "_cbh_f": true}
				scopes := []ast.Node{fl.Body}
				if fl.Type.Results != nil {
					scopes = append(scopes, fl.Type.Results)
				}
				for _, n := range scopes {
					ast.Inspect(n, func(n ast.Node) bool {
						if sel, ok := n.(*ast.SelectorExpr); ok {
							if id, ok := sel.X.(*ast.Ident); ok {
								outer[id.Name] = true
							}
						}
						return true
					})
				}
				for _, nm := range callbackLitDecls(fl) {
					if outer[nm] {
						t.Errorf("%s: %T.cbLit declares %s, which it refers to from outside:\n%s", fn.GoName(), abi, nm, lit)
					}
				}
			}
		}
	}
	if seen != 7 {
		t.Errorf("checked %d callbacks, want 7", seen)
	}
}
