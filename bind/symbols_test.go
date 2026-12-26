// Copyright 2015-present, The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package bind

import (
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// TestAddSignatureTypeHoldsGILThroughoutClosure guards against the family of
// GIL bugs already fixed once for complex64/complex128 arguments (see
// needsGILForArgMarshal in gen_func.go): generated code that touches a raw
// *C.PyObject must never run outside a PyGILState_Ensure/Release bracket.
//
// addSignatureType's py2go closure is the one place this whole family shows
// up together: it builds a PyTuple from the Go-side arguments (PyTuple_New/
// SetItem, via buildTuple), invokes the Python callback
// (PyObject_CallObject), and converts the *C.PyObject result back to a Go
// value (pyObjectToGo, e.g. PyBytes_AsString) before decref'ing it. All of
// that touches raw PyObjects and must happen inside the single
// PyGILState_Ensure/Release the closure takes out -- not just the tuple
// build (buildTuple itself does not bracket its own output; it relies on
// its only caller, this closure, to hold the GIL across build, call, and
// return-conversion together). Getting the release point wrong here is not
// hypothetical: _examples/funcs' CallBackRval passes a bool-returning
// callback through exactly this path today.
func TestAddSignatureTypeHoldsGILThroughoutClosure(t *testing.T) {
	sig := types.NewSignature(nil,
		types.NewTuple(types.NewVar(token.NoPos, nil, "x", types.Typ[types.Int])),
		types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])),
		false)

	if err := current.addSignatureType(nil, nil, sig, 0, "sigtest_id", "sigtest"); err != nil {
		t.Fatalf("addSignatureType returned error: %v", err)
	}

	sym := current.symtype(sig)
	if sym == nil {
		t.Fatalf("addSignatureType did not register a symbol for %s", current.fullTypeString(sig))
	}
	got := sym.py2go

	ensureIdx := strings.Index(got, "C.PyGILState_Ensure()")
	lastTupleIdx := strings.LastIndex(got, "C.PyTuple_")
	callIdx := strings.Index(got, "C.PyObject_CallObject(")
	nilIdx := strings.Index(got, "if _fcret == nil {")
	convIdx := strings.Index(got, "C.PyBytes_AsString(_fcret)")
	decrefIdx := strings.Index(got, "C.gopy_decref(_fcret)")
	errIdx := strings.LastIndex(got, "C.gopy_err_handle()")
	releaseIdx := strings.LastIndex(got, "C.PyGILState_Release(_gstate)")

	for name, idx := range map[string]int{
		"PyGILState_Ensure":        ensureIdx,
		"PyTuple_*":                lastTupleIdx,
		"PyObject_CallObject":      callIdx,
		"_fcret == nil":            nilIdx,
		"PyBytes_AsString":         convIdx,
		"gopy_decref(_fcret)":      decrefIdx,
		"final gopy_err_handle":    errIdx,
		"final PyGILState_Release": releaseIdx,
	} {
		if idx == -1 {
			t.Fatalf("could not locate expected %s call in generated closure:\n%s", name, got)
		}
	}

	// Everything that touches a PyObject -- building the tuple, invoking
	// the callback, converting and decref'ing the result -- must occur
	// strictly between the Ensure and the final Release. The result is
	// converted only once it is known not to be NULL, and before the decref
	// that may free what the conversion reads. Errors are reported after
	// the conversion, which can raise one of its own.
	if !(ensureIdx < lastTupleIdx && lastTupleIdx < callIdx && callIdx < nilIdx &&
		nilIdx < convIdx && convIdx < decrefIdx && convIdx < errIdx &&
		decrefIdx < releaseIdx && errIdx < releaseIdx) {
		t.Fatalf("generated closure does not hold the GIL across the entire "+
			"build-tuple/call/check/convert/decref/report sequence:\n%s", got)
	}
}

// TestAddSignatureTypeVoidDecrefsResult checks that a callback with no
// result still releases the object the Python callable returned.
func TestAddSignatureTypeVoidDecrefsResult(t *testing.T) {
	sig := types.NewSignature(nil, nil, nil, false)

	if err := current.addSignatureType(nil, nil, sig, 0, "sigtest_void_id", "sigtest_void"); err != nil {
		t.Fatalf("addSignatureType returned error: %v", err)
	}

	sym := current.symtype(sig)
	if sym == nil {
		t.Fatalf("addSignatureType did not register a symbol for %s", current.fullTypeString(sig))
	}
	got := sym.py2go

	callIdx := strings.Index(got, "_fcret := C.PyObject_CallObject(")
	decrefIdx := strings.Index(got, "C.gopy_decref(_fcret)")
	releaseIdx := strings.LastIndex(got, "C.PyGILState_Release(_gstate)")
	if callIdx == -1 || decrefIdx == -1 || !(callIdx < decrefIdx && decrefIdx < releaseIdx) {
		t.Fatalf("generated closure does not decref the callable's result before releasing the GIL:\n%s", got)
	}
}

func TestGoSafeNames(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		pkgnm string
		want  []string
	}{
		{"no collision", []string{"x", "y"}, "packet", []string{"x", "y"}},
		{"package name", []string{"packet"}, "packet", []string{"_packet"}},
		{"package name among others", []string{"a", "packet", "b"}, "packet", []string{"a", "_packet", "b"}},
		{"empty name", []string{""}, "packet", []string{"arg_0"}},
		{"empty name colliding", []string{"", ""}, "arg_1", []string{"arg_0", "_arg_1"}},
		{"python keyword", []string{"lambda"}, "packet", []string{"mylambda"}},
		{"python keyword colliding", []string{"lambda"}, "mylambda", []string{"_mylambda"}},
		{"python keyword next to its rename", []string{"lambda", "mylambda"}, "", []string{"mylambda", "_mylambda"}},
		{"double collision", []string{"packet", "_packet"}, "packet", []string{"__packet", "_packet"}},
		{"triple collision", []string{"_packet", "packet", "__packet"}, "packet", []string{"_packet", "___packet", "__packet"}},
		{"prefixed arg without collision", []string{"_packet"}, "packet", []string{"_packet"}},
		{"no package", []string{"packet"}, "", []string{"packet"}},
		{"blank", []string{"_", "_"}, "", []string{"__", "___"}},
		{"shim locals", []string{"_saved_thread", "vifc", "__err", "cret", "_handle", "goRun"}, "", []string{"__saved_thread", "_vifc", "___err", "_cret", "__handle", "_goRun"}},
		{"callback locals", []string{"_fun_arg", "_gstate", "_fcargs", "_fcret", "_fcretgo"}, "", []string{"__fun_arg", "__gstate", "__fcargs", "__fcret", "__fcretgo"}},
		{"premarshal", []string{"_premarshal0", "_premarshal12"}, "", []string{"__premarshal0", "__premarshal12"}},
		{"imports", []string{"C", "gopyh", "reflect", "unsafe"}, "", []string{"_C", "_gopyh", "_reflect", "_unsafe"}},
		{"go predeclared", []string{"nil", "int", "len", "true"}, "", []string{"_nil", "_int", "_len", "_true"}},
		{"c keywords", []string{"char", "double", "void", "_Bool", "restrict"}, "", []string{"_char", "_double", "_void", "__Bool", "_restrict"}},
		{"c macros", []string{"NULL", "Py_None"}, "", []string{"_NULL", "_Py_None"}},
		{"c++ keywords", []string{"this", "template", "namespace"}, "", []string{"_this", "_template", "_namespace"}},
		{"helpers", []string{"boolPyToGo", "complex128GoToPy", "deptrFromHandle_Slice_int", "ptrFromHandle_Ptr_x_T", "handleFromPtr_Ptr_x_T", "gopy_decref"}, "",
			[]string{"_boolPyToGo", "_complex128GoToPy", "_deptrFromHandle_Slice_int", "_ptrFromHandle_Ptr_x_T", "_handleFromPtr_Ptr_x_T", "_gopy_decref"}},
		{"plain c callback locals", []string{"_cbh_f", "_cbs_f", "_cbfp_f"}, "", []string{"__cbh_f", "__cbs_f", "__cbfp_f"}},
		{"rename next to its target", []string{"int", "_int"}, "", []string{"__int", "_int"}},
		{"fuzz seed packet", []string{"packet", "_packet", "int", "_int", "__packet"}, "packet", []string{"___packet", "_packet", "__int", "_int", "__packet"}},
		{"fuzz seed blanks", []string{"_", "_", "lambda", "mylambda", ""}, "", []string{"__", "___", "mylambda", "_mylambda", "arg_4"}},
		{"near misses kept", []string{"handle", "estr2", "PyToGoX", "myint", "self"}, "", []string{"handle", "estr2", "PyToGoX", "myint", "myself"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := goSafeNames(tt.args, tt.pkgnm)
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("goSafeNames(%q, %q) = %q, want %q", tt.args, tt.pkgnm, got, tt.want)
			}
		})
	}
}

func TestGoSafeSplitNames(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		split []bool
		pkgnm string
		want  []string
	}{
		{"no collision", []string{"a", "a_re"}, []bool{true, true}, "packet", []string{"a", "a_re"}},
		{"real part is package", []string{"zz"}, []bool{true}, "zz_re", []string{"_zz"}},
		{"imaginary part is package", []string{"zz"}, []bool{true}, "zz_im", []string{"_zz"}},
		{"rename taken", []string{"zz", "_zz"}, []bool{true, true}, "zz_im", []string{"__zz", "_zz"}},
		{"rename collides again", []string{"_zz", "zz"}, []bool{true, true}, "_zz_re", []string{"__zz", "zz"}},
		{"after reserved rename", []string{"char"}, []bool{true}, "_char_re", []string{"__char"}},
		{"package itself", []string{"zz"}, []bool{true}, "zz", []string{"_zz"}},
		{"part is another parameter", []string{"c", "c_re"}, []bool{true, false}, "packet", []string{"_c", "c_re"}},
		{"part is a later parameter", []string{"c_im", "c"}, []bool{false, true}, "packet", []string{"c_im", "_c"}},
		{"plain names untouched", []string{"n", "c"}, []bool{false, true}, "packet", []string{"n", "c"}},
		{"split base is a plain name", []string{"c", "_c"}, []bool{true, false}, "c_re", []string{"__c", "_c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := goSafeSplitNames(tt.args, tt.split, tt.pkgnm)
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("goSafeSplitNames(%q, %v, %q) = %q, want %q", tt.args, tt.split, tt.pkgnm, got, tt.want)
			}
		})
	}
}
