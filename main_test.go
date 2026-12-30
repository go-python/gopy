// Copyright 2015-present, The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/go-python/gopy/bind"
)

var (
	testBackends = map[string]string{}
	features     = map[string][]string{
		"_examples/hi":           []string{"py3"},
		"_examples/gobytes":      []string{"py3"},
		"_examples/funcs":        []string{"py3"},
		"_examples/sliceptr":     []string{"py3"},
		"_examples/simple":       []string{"py3"},
		"_examples/empty":        []string{"py3"},
		"_examples/named":        []string{"py3"},
		"_examples/structs":      []string{"py3"},
		"_examples/consts":       []string{"py3"},
		"_examples/vars":         []string{"py3"},
		"_examples/seqs":         []string{"py3"},
		"_examples/cgo":          []string{"py3"},
		"_examples/pyerrors":     []string{"py3"},
		"_examples/iface":        []string{"py3"},
		"_examples/pointers":     []string{"py3"},
		"_examples/arrays":       []string{"py3"},
		"_examples/slices":       []string{"py3"},
		"_examples/maps":         []string{"py3"},
		"_examples/gostrings":    []string{"py3"},
		"_examples/rename":       []string{"py3"},
		"_examples/lot":          []string{"py3"},
		"_examples/unicode":      []string{"py3"},
		"_examples/osfile":       []string{"py3"},
		"_examples/gopygc":       []string{"py3"},
		"_examples/cstrings":     []string{"py3"},
		"_examples/pkgconflict":  []string{"py3"},
		"_examples/variadic":     []string{"py3"},
		"_examples/gilstring":    []string{"py3"},
		"_examples/callbacks":    []string{"py3"},
		"_examples/cgoldflags":   []string{"py3"},
		"_examples/packet":       []string{"py3"},
		"_examples/gopy_r":       []string{"py3"},
		"_examples/complexfuncs": []string{"py3"},
	}

	testEnvironment = os.Environ()
)

func init() {
	os.Setenv("GOFLAGS", "-mod=mod")
	testEnvironment = append(testEnvironment, "GOFLAGS=-mod=mod")
}

func TestGovet(t *testing.T) {
	t.Parallel()
	cmd := exec.Command("go", "vet", "./...")
	buf := new(bytes.Buffer)
	cmd.Stdout = buf
	cmd.Stderr = buf
	err := cmd.Run()
	if err != nil {
		t.Fatalf("error running %s:\n%s\n%v", "go vet", buf.String(), err)
	}
}

func TestGofmt(t *testing.T) {
	t.Parallel()
	exe, err := exec.LookPath("goimports")
	if err != nil {
		switch e := err.(type) {
		case *exec.Error:
			if e.Err == exec.ErrNotFound {
				exe, err = exec.LookPath("gofmt")
			}
		}
	}
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(exe, "-d", ".")
	buf := new(bytes.Buffer)
	cmd.Stdout = buf
	cmd.Stderr = buf

	err = cmd.Run()
	if err != nil {
		t.Fatalf("error running %s:\n%s\n%v", exe, buf.String(), err)
	}

	if len(buf.Bytes()) != 0 {
		t.Errorf("some files were not gofmt'ed:\n%s\n", buf.String())
	}
}

func TestGoPyErrors(t *testing.T) {
	t.Parallel()
	pyvm := testBackends["py3"]
	workdir, err := os.MkdirTemp("", "gopy-")
	if err != nil {
		t.Fatalf("could not create workdir: %v\n", err)
	}
	t.Logf("pyvm: %s making work dir: %s\n", pyvm, workdir)
	defer os.RemoveAll(workdir)

	curPkgPath := reflect.TypeOf(pkg{}).PkgPath()
	fpath := filepath.Join(curPkgPath, "_examples/gopyerrors")
	cmd := exec.Command("go", "run", ".", "gen", "-vm="+pyvm, "-output="+workdir, fpath)
	t.Logf("running: %v\n", cmd.Args)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("could not run %v: %+v\n", strings.Join(cmd.Args, " "), err)
	}
	contains := `--- Processing package: github.com/go-python/gopy/_examples/gopyerrors ---
ignoring python incompatible function: .func github.com/go-python/gopy/_examples/gopyerrors.NotErrorMany() (int, int): func() (int, int): gopy: second result value must be of type error: func() (int, int)
ignoring python incompatible method: gopyerrors.func (*github.com/go-python/gopy/_examples/gopyerrors.Struct).NotErrorMany() (int, string): func() (int, string): gopy: second result value must be of type error: func() (int, string)
ignoring python incompatible method: gopyerrors.func (*github.com/go-python/gopy/_examples/gopyerrors.Struct).TooMany() (int, int, string): func() (int, int, string): gopy: too many results to return: func() (int, int, string)
ignoring python incompatible function: .func github.com/go-python/gopy/_examples/gopyerrors.TooMany() (int, int, string): func() (int, int, string): gopy: too many results to return: func() (int, int, string)
`
	if got, want := string(out), contains; !strings.Contains(got, want) {
		t.Fatalf("%v does not contain\n%v\n", got, want)
	}
}

func TestVersion(t *testing.T) {
	t.Parallel()
	cmd := exec.Command("go", "run", ".", "version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("could not run %v: %+v\n%s", strings.Join(cmd.Args, " "), err, out)
	}
	got := strings.TrimSpace(string(out))
	want := fmt.Sprintf("gopy version %s (commit %s, built %s)", Version, GitCommit, VersionDate)
	if got != want {
		t.Fatalf("gopy version = %q, want %q", got, want)
	}
}

func TestVersionLdflags(t *testing.T) {
	t.Parallel()
	workdir, err := os.MkdirTemp("", "gopy-version-ldflags-")
	if err != nil {
		t.Fatalf("could not create workdir: %v\n", err)
	}
	defer os.RemoveAll(workdir)

	binName := "gopy-versioned"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(workdir, binName)
	const (
		wantCommit = "deadbeef"
		wantDate   = "2026-01-02 03:04 UTC"
	)
	ldflags := fmt.Sprintf("-X 'main.GitCommit=%s' -X 'main.VersionDate=%s'", wantCommit, wantDate)

	build := exec.Command("go", "build", "-ldflags", ldflags, "-o", binPath, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("could not build with ldflags: %+v\n%s", err, out)
	}

	out, err := exec.Command(binPath, "version").CombinedOutput()
	if err != nil {
		t.Fatalf("could not run %s version: %+v\n%s", binPath, err, out)
	}
	got := strings.TrimSpace(string(out))
	want := fmt.Sprintf("gopy version %s (commit %s, built %s)", Version, wantCommit, wantDate)
	if got != want {
		t.Fatalf("gopy version (ldflags-stamped) = %q, want %q", got, want)
	}
}

func TestGenHeaderHasVersion(t *testing.T) {
	t.Parallel()
	pyvm := testBackends["py3"]
	workdir, err := os.MkdirTemp("", "gopy-")
	if err != nil {
		t.Fatalf("could not create workdir: %v\n", err)
	}
	defer os.RemoveAll(workdir)

	curPkgPath := reflect.TypeOf(pkg{}).PkgPath()
	fpath := filepath.Join(curPkgPath, "_examples/hi")
	cmd := exec.Command("go", "run", ".", "gen", "-vm="+pyvm, "-output="+workdir, fpath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("could not run %v: %+v\n%s", strings.Join(cmd.Args, " "), err, out)
	}

	want := fmt.Sprintf("generated by gopy version %s.", Version)
	for _, fname := range []string{"hi.go", "build.py", "Makefile", "hi.py"} {
		b, err := os.ReadFile(filepath.Join(workdir, fname))
		if err != nil {
			t.Fatalf("could not read generated %s: %v", fname, err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("%s does not contain %q:\n%s", fname, want, string(b))
		}
	}
}

func TestHi(t *testing.T) {
	t.Parallel()
	path := "_examples/hi"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`hi from go
hello you from go
working...
worked for 2 hours
working...
working...
worked for 4 hours
--- doc(hi)...

package hi exposes a few Go functions to be wrapped and used from Python.


--- hi.Universe: 42
--- hi.Version: 0.1
--- hi.Debug(): False
--- hi.Set_Debug(true)
--- hi.Debug(): True
--- hi.Set_Debug(false)
--- hi.Debug(): False
--- hi.Anon(): hi.Person{Name="<nobody>", Age=1}
--- new anon: hi.Person{Name="you", Age=24}
--- hi.Set_Anon(hi.NewPerson('you', 24))...
--- hi.Anon(): hi.Person{Name="you", Age=24}
--- doc(hi.Hi)...
Hi() 
	
	Hi prints hi from Go
	
--- hi.Hi()...
--- doc(hi.Hello)...
Hello(str s) 
	
	Hello prints a greeting from Go
	
--- hi.Hello('you')...
--- doc(hi.Add)...
Add(int i, int j) int
	
	Add returns the sum of its arguments.
	
--- hi.Add(1, 41)...
42
--- hi.Concat('4', '2')...
42
--- hi.LookupQuestion(42)...
Life, the Universe and Everything
--- hi.LookupQuestion(12)...
caught: Wrong answer: 12 != 42
--- doc(hi.Person):
Person is a simple struct

--- p = hi.Person()...
--- p: hi.Person{Name="", Age=0}
--- p.Name: 
--- p.Age: 0
--- doc(hi.Greet):
Greet() str
		
		Greet sends greetings
		
--- p.Greet()...
Hello, I am 
--- p.String()...
hi.Person{Name="", Age=0}
--- doc(p):
Person is a simple struct

--- p.Name = "foo"...
--- p.Age = 42...
--- p.String()...
hi.Person{Name="foo", Age=42}
--- p.Age: 42
--- p.Name: foo
--- p.Work(2)...
--- p.Work(24)...
caught: can't work for 24 hours!
--- p.Salary(2): 20
--- p.Salary(24): caught: can't work for 24 hours!
--- Person.__init__
caught: argument 2 must be str, not int | err-type: <class 'TypeError'>
caught: 'str' object cannot be interpreted as an integer | err-type: <class 'TypeError'>
*ERROR* no exception raised!
hi.Person{Name="name", Age=0}
hi.Person{Name="name", Age=42}
hi.Person{Name="name", Age=42}
hi.Person{Name="name", Age=42}
--- hi.NewPerson('me', 666): hi.Person{Name="me", Age=666}
--- hi.NewPersonWithAge(666): hi.Person{Name="stranger", Age=666}
--- hi.NewActivePerson(4):
hi.Person{Name="", Age=0}
--- c = hi.Couple()...
hi.Couple{P1=hi.Person{Name="", Age=0}, P2=hi.Person{Name="", Age=0}}
--- c.P1: hi.Person{Name="", Age=0}
--- c: hi.Couple{P1=hi.Person{Name="tom", Age=5}, P2=hi.Person{Name="bob", Age=2}}
--- c = hi.NewCouple(tom, bob)...
hi.Couple{P1=hi.Person{Name="tom", Age=50}, P2=hi.Person{Name="bob", Age=41}}
hi.Couple{P1=hi.Person{Name="mom", Age=50}, P2=hi.Person{Name="bob", Age=51}}
--- Couple.__init__
hi.Couple{P1=hi.Person{Name="p1", Age=42}, P2=hi.Person{Name="p2", Age=52}}
hi.Couple{P1=hi.Person{Name="p1", Age=42}, P2=hi.Person{Name="p2", Age=52}}
hi.Couple{P1=hi.Person{Name="p2", Age=52}, P2=hi.Person{Name="p1", Age=42}}
caught: supplied argument type <class 'int'> is not a go.GoClass | err-type: <class 'TypeError'>
caught: supplied argument type <class 'int'> is not a go.GoClass | err-type: <class 'TypeError'>
caught: supplied argument type <class 'int'> is not a go.GoClass | err-type: <class 'TypeError'>
--- testing GC...
--- len(objs): 100000
--- len(vs): 100000
--- testing GC... [ok]
--- testing array...
arr: hi.Array_2_int len: 2 handle: 300036 [1, 2]
len(arr): 2
arr[0]: 1
arr[1]: 2
arr[2]: caught: slice index out of range
arr: hi.Array_2_int len: 2 handle: 300036 [1, 2]
len(arr): 2
mem(arr): caught: memoryview: a bytes-like object is required, not 'Array_2_int'
--- testing slice...
slice: go.Slice_int len: 2 handle: 300037 [1, 2]
len(slice): 2
slice[0]: 1
slice[1]: 2
slice[2]: caught: slice index out of range
slice: go.Slice_int len: 2 handle: 300037 [1, 42]
slice repr: go.Slice_int([1, 42])
len(slice): 2
mem(slice): caught: memoryview: a bytes-like object is required, not 'Slice_int'
OK
`),
	})

}

func TestBytes(t *testing.T) {
	t.Parallel()
	path := "_examples/gobytes"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`Python bytes: b'\x00\x01\x02\x03'
Go slice:  go.Slice_byte len: 10 handle: 1 [0, 1, 2, 3, 4, 5, 6, 7, 8, 9]
gobytes.HashBytes from Go bytes: gobytes.Array_4_byte len: 4 handle: 2 [12, 13, 81, 81]
Python bytes to Go:  go.Slice_byte len: 4 handle: 3 [0, 1, 2, 3]
Go bytes to Python:  b'\x03\x04\x05'
Go empty slice:  go.Slice_byte len: 0 handle: 5 []
Go empty bytes to Python:  b''
Python empty bytes to Go:  go.Slice_byte len: 0 handle: 6 []
Go empty bytes round-trip:  b''
OK
`),
	})

}

func TestBindFuncs(t *testing.T) {
	t.Parallel()
	path := "_examples/funcs"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`got return value: true
got nil
ofs FieldI: 42 FieldS: str field
fs.CallBack(22, cbfun)...
in python cbfun: FieldI:  42  FieldS:  str field  ival:  22  sval:  str field
fs.CallBackIf(22, cbfunif)...
in python cbfunif: FieldI:  42  FieldS:  str field  ival:  22  ifval:  str field
fs.CallBackRval(22, cbfunrval)...
in python cbfunrval: FieldI:  42  FieldS:  str field  ival:  22  ifval:  str field
fs.CallBack(32, cls.ClassFun)...
in python class fun: FieldI:  42  FieldS:  str field  ival:  32  sval:  str field
cls.CallSelf...
in python class fun: FieldI:  42  FieldS:  str field  ival:  77  sval:  str field
fs.ObjArg with nil
fs.ObjArg with fs
OK
`),
	})
}

func TestBindCallbacks(t *testing.T) {
	t.Parallel()
	path := "_examples/callbacks"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`--- Each: int and string arguments
each: 0 item-0
each: 1 item-1
each: 2 item-2
--- Mixed: bool, float and uint8 arguments
mixed: True 1.5 200
mixed: False -2.25 7
--- Twice: no arguments
twice: 2
--- Counter.Visit: a Go struct arrives as a handle
visit: 1 1
visit: 2 2
counter: 2
--- Describe: an interface{} arrives as a string
describe: 'a string'
describe: '1.5s'
--- Count: a bool result
count: 4
--- Sum: an int result
sum: 30
--- Widest: a uint result
widest: 30
--- Apply: a float result
apply: 3.0
--- Counter.Check: a handle argument and a bool result
check: True
--- a bound method
box: [(0, 'item-0'), (1, 'item-1')]
--- called from another goroutine
goroutine: 7
--- an exception in a callback is reported, and Go carries on
calls: 3 reported: 3
--- a callback Go keeps and calls after the call it was passed to returned
kept: exit code 0
--- a kept callback's result: refused calls answer the zero value
kept check: exit code 0 zero value if refused: True
OK
`),
	})
}

// cgoldflagsWant is _examples/cgoldflags/test.py's expected output.
var cgoldflagsWant = []byte(`answer: 42
system verify: False
OK
`)

// cgoLDFlagsLib is the C library _examples/cgoldflags links in through its
// #cgo LDFLAGS.  It is built once, for every test that needs it, and
// removed by TestMain: a test removing it itself would pull it out from
// under another test still linking against it.
var (
	cgoLDFlagsLibOnce sync.Once
	cgoLDFlagsLibErr  error
	cgoLDFlagsLib     = filepath.Join("_examples", "cgoldflags", "clib", "libgopyanswer.a")
)

// buildCgoLDFlagsLib builds cgoLDFlagsLib, as a static archive (compiled as
// PIC, for the module it ends up in), unless already built.
func buildCgoLDFlagsLib(t *testing.T) {
	t.Helper()
	cgoLDFlagsLibOnce.Do(func() { cgoLDFlagsLibErr = buildCgoLDFlagsLibOnce() })
	if cgoLDFlagsLibErr != nil {
		t.Fatal(cgoLDFlagsLibErr)
	}
}

func buildCgoLDFlagsLibOnce() error {
	dir := filepath.Dir(cgoLDFlagsLib)
	goenv := func(name string) (string, error) {
		out, err := exec.Command("go", "env", name).Output()
		if err != nil {
			return "", fmt.Errorf("go env %s: %v", name, err)
		}
		return strings.TrimSpace(string(out)), nil
	}
	run := func(name string, args ...string) error {
		if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			return fmt.Errorf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
		}
		return nil
	}
	tmp, err := os.MkdirTemp("", "gopyanswer-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	obj := filepath.Join(tmp, "gopyanswer.o")
	cc, err := goenv("CC")
	if err != nil {
		return err
	}
	ar, err := goenv("AR")
	if err != nil {
		return err
	}
	ccArgs := strings.Fields(cc)
	if err := run(ccArgs[0], append(ccArgs[1:], "-c", "-fPIC", "-o", obj, filepath.Join(dir, "gopyanswer.c"))...); err != nil {
		return err
	}
	return run(ar, "rcs", cgoLDFlagsLib, obj)
}

// TestBindCgoLDFlags checks that the libraries a package's cgo code and
// the standard library ask for get linked in, by gopy build.
func TestBindCgoLDFlags(t *testing.T) {
	t.Parallel()
	buildCgoLDFlagsLib(t)
	path := "_examples/cgoldflags"
	testPkg(t, pkg{
		path: path,
		lang: features[path],
		cmd:  "build",
		want: cgoldflagsWant,
	})
}

// TestMakefileCgoLDFlags is TestBindCgoLDFlags with the Makefile gopy gen
// writes.
func TestMakefileCgoLDFlags(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make not found")
	}
	buildCgoLDFlagsLib(t)
	path := "_examples/cgoldflags"
	testPkg(t, pkg{
		path: path,
		lang: features[path],
		cmd:  "gen",
		make: true,
		want: cgoldflagsWant,
	})
}

// TestBenchJSON checks that _examples/bench/bench_json.py turns the table
// run.sh prints into the entries CI stores for github-action-benchmark
// (customSmallerIsBetter): a time per call for each function, and the peak
// memory, for each backend.
func TestBenchJSON(t *testing.T) {
	t.Parallel()
	pyvm, ok := testBackends["py3"]
	if !ok {
		t.Skip("python3 not found")
	}
	const table = `building gopy...
backend       calls        add (s)     concat (s)  peak (KB)
pybindgen      1000       0.000500       0.001250      10240
cffi           1000       0.002000       0.004000      20480
`
	cmd := exec.Command(pyvm, filepath.Join("_examples", "bench", "bench_json.py"))
	cmd.Stdin = strings.NewReader(table)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("bench_json.py: %v", err)
	}
	type entry struct {
		Name  string  `json:"name"`
		Unit  string  `json:"unit"`
		Value float64 `json:"value"`
		Extra string  `json:"extra"`
	}
	var got []entry
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("bench_json.py printed %q: %v", out, err)
	}
	want := []entry{
		{"pybindgen: Add", "us/call", 0.5, "1000 calls"},
		{"pybindgen: Concat", "us/call", 1.25, "1000 calls"},
		{"pybindgen: peak memory", "KB", 10240, ""},
		{"cffi: Add", "us/call", 2, "1000 calls"},
		{"cffi: Concat", "us/call", 4, "1000 calls"},
		{"cffi: peak memory", "KB", 20480, ""},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("bench_json.py =\n%+v\nwant\n%+v", got, want)
	}
}

// simpleWant is _examples/simple/test.py's expected output.
var simpleWant = []byte(`doc(pkg):
'\nsimple is a simple package.\n\n'
pkg.Func()...
fct = pkg.Func...
fct()...
pkg.Add(1,2)= 3
pkg.Bool(True)= True
pkg.Bool(False)= False
pkg.Uint8(200)= 200
pkg.Comp64Add((3+4j), (2+5j)) = (5+9j)
pkg.Comp128Add((3+4j), (2+5j)) = (5+9j)
OK
`)

func TestBindSimple(t *testing.T) {
	t.Parallel()
	path := "_examples/simple"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want:   simpleWant,
	})
}

// TestMakefile builds _examples/simple with the Makefile gopy gen writes,
// rather than with gopy build, under the backend GOPY_BACKEND selects.
func TestMakefile(t *testing.T) {
	t.Parallel()
	if _, err := bind.BackendFromEnv(); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make not found")
	}
	path := "_examples/simple"
	testPkg(t, pkg{
		path: path,
		lang: features[path],
		cmd:  "gen",
		make: true,
		want: simpleWant,
	})
}

// TestPkg builds _examples/simple as an installable package with gopy pkg,
// under the backend GOPY_BACKEND selects.
func TestPkg(t *testing.T) {
	t.Parallel()
	path := "_examples/simple"
	testPkg(t, pkg{
		path: path,
		lang: features[path],
		cmd:  "pkg",
		want: simpleWant,
	})
}

// TestExe checks that gopy exe builds _examples/simple into an executable,
// beside the files of an installable package, under every GOPY_BACKEND
// (capi standing in for one that can't embed the interpreter, see
// backendForMode).  It doesn't run the executable: that needs libpython on
// the loader's search path, which depends on how the interpreter was
// installed.
func TestExe(t *testing.T) {
	t.Parallel()
	vm := testBackends["py3"]
	if vm == "" {
		t.Skip("python3 not found")
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	writeGoMod(t, cwd, out)
	if err := runGopy([]string{"exe", "-vm=" + vm, "-output=" + out, "github.com/go-python/gopy/_examples/simple"}); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(out, "simple", exeName("simple"))
	for _, f := range []string{filepath.Join(out, "setup.py"), exe} {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("gopy exe didn't write %s: %v", f, err)
		}
	}
}

// TestBackendForMode checks that gopy exe builds with capi in place of a
// backend that can't embed the interpreter (cffi, pybind11, nanobind), and
// that every other mode, and gopy exe with any other backend, keeps the
// backend GOPY_BACKEND selects.
func TestBackendForMode(t *testing.T) {
	for _, tc := range []struct {
		env     bind.Backend
		exeWant bind.Backend
	}{
		{env: "", exeWant: bind.BackendPyBindGen},
		{env: bind.BackendPyBindGen, exeWant: bind.BackendPyBindGen},
		{env: bind.BackendCAPI, exeWant: bind.BackendCAPI},
		{env: bind.BackendCFFI, exeWant: bind.BackendCAPI},
		{env: bind.BackendPyBind11, exeWant: bind.BackendCAPI},
		{env: bind.BackendNanobind, exeWant: bind.BackendCAPI},
	} {
		t.Setenv(bind.BackendEnvVar, string(tc.env))
		want, err := bind.BackendFromEnv()
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []bind.BuildMode{bind.ModeGen, bind.ModeBuild, bind.ModePkg, bind.ModeExe} {
			if mode == bind.ModeExe {
				want = tc.exeWant
			}
			got, err := backendForMode(mode)
			if err != nil {
				t.Errorf("%s=%q, mode %s: %v", bind.BackendEnvVar, tc.env, mode, err)
			} else if got != want {
				t.Errorf("%s=%q, mode %s: backend %q, want %q", bind.BackendEnvVar, tc.env, mode, got, want)
			}
		}
	}

	t.Setenv(bind.BackendEnvVar, "bogus")
	if _, err := backendForMode(bind.ModeExe); err == nil {
		t.Errorf("%s=bogus, mode exe: no error", bind.BackendEnvVar)
	}
}

func TestBindEmpty(t *testing.T) {
	t.Parallel()
	path := "_examples/empty"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`doc(pkg):
'\nPackage empty does not expose anything.\nWe may want to wrap and import it just for its side-effects.\n\n'
OK
`),
	})
}

func TestBindPointers(t *testing.T) {
	t.Parallel()
	path := "_examples/pointers"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`s = pointers.S(2)
s = pointers.S{Value=2, handle=1}
s.Value = 2
OK
`),
	})
}

func TestBindNamed(t *testing.T) {
	t.Parallel()
	path := "_examples/named"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`doc(named): '\npackage named tests various aspects of named types.\n\n'
s = named.Slice()
s = named.named_Slice len: 0 handle: 1 []
s = named.Slice([1,2])
s = named.named_Slice len: 2 handle: 2 [1.0, 2.0]
s = named.Slice(range(10))
s = named.named_Slice len: 10 handle: 3 [0.0, 1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0]
s = named.Slice(xrange(10))
s = named.named_Slice len: 10 handle: 4 [0.0, 1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0]
OK
`),
	})
}

func TestBindStructs(t *testing.T) {
	t.Parallel()
	path := "_examples/structs"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`s = structs.S()
s = structs.S{handle=1}
s.Init()
s.Upper('boo')= 'BOO'
s1 = structs.S1()
s1 = structs.S1{handle=2}
caught error: 'S1' object has no attribute 'private'
s2 = structs.S2()
s2 = structs.S2{Public=1, handle=5}
s2 = structs.S2{Public=42, handle=7}
s2.Public = 42
caught error: 'S2' object has no attribute 'private'
s2child = S2Child{S2: structs.S2{Public=42, handle=8, local=123}, local: 123}
s2child.Public = 42
s2child.local = 123
caught error: 'S2Child' object has no attribute 'private'
s3.X,Y = 3,4
OK
`),
	})
}

func TestBindConsts(t *testing.T) {
	t.Parallel()
	path := "_examples/consts"
	// NOTE: python2 does not properly output .666 decimals for unknown reasons.
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`c1 = c1
c2 = 42
c3 = 666.666
c4 = c4
c5 = 42
c6 = 42
c7 = 666.666
k1 = 1
k2 = 2
OK
`),
	})
}

func TestBindVars(t *testing.T) {
	t.Parallel()
	path := "_examples/vars"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`doc(vars):
None
doc(vars.V1()):
'\n\tV1 Gets Go Variable: vars.V1\n\t\n\t'
doc(vars.Set_V1()):
'\n\tSet_V1 Sets Go Variable: vars.V1\n\t\n\t'
Initial values
v1 = v1
v2 = 42
v3 = 666.666
v4 = c4
v5 = 42
v6 = 42
v7 = 666.666
k1 = 1
k2 = 2
New values
v1 = test1
v2 = 90
v3 = 1111.1111
v4 = test2
v5 = 50
v6 = 50
v7 = 1111.1111
k1 = 123
k2 = 456
vars.Doc() = 'A variable with some documentation'
doc of vars.Doc = '\n\tDoc Gets Go Variable: vars.Doc\n\tDoc is a top-level string with some documentation attached.\n\t\n\t'
doc of vars.Set_Doc = '\n\tSet_Doc Sets Go Variable: vars.Doc\n\tDoc is a top-level string with some documentation attached.\n\t\n\t'
OK
`),
	})
}

func TestBindSeqs(t *testing.T) {
	t.Parallel()
	path := "_examples/seqs"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`doc(seqs): '\npackage seqs tests various aspects of sequence types.\n\n'
s = seqs.Slice()
s = seqs.seqs_Slice len: 0 handle: 1 []
s = seqs.Slice([1,2])
s = seqs.seqs_Slice len: 2 handle: 2 [1.0, 2.0]
s = seqs.Slice(range(10))
s = seqs.seqs_Slice len: 10 handle: 3 [0.0, 1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0]
s = seqs.Slice(xrange(10))
s = seqs.seqs_Slice len: 10 handle: 4 [0.0, 1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0]
s = seqs.Slice()
s = seqs.seqs_Slice len: 0 handle: 5 []
s += [1,2]
s = seqs.seqs_Slice len: 2 handle: 5 [1.0, 2.0]
s += [10,20]
s = seqs.seqs_Slice len: 4 handle: 5 [1.0, 2.0, 10.0, 20.0]
OK
`),
	})
}

func TestBindInterfaces(t *testing.T) {
	t.Parallel()
	path := "_examples/iface"
	// NOTE: python2 outputs this in a different order, so test fails, but results are the same
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`t.F [CALLED]
iface.CallIface...
t.F [CALLED]
iface.CallIface... [DONE]
iface as string: test string
iface as string: 42
iface as handle: &{0 }
iface as handle: <nil>
doc(iface): '\npackage iface tests various aspects of interfaces.\n\n'
t = iface.T()
t.F()
iface.CallIface(t)
iface.IfaceString("test string"
iface.IfaceString(str(42))
iface.IfaceHandle(t)
iface.IfaceHandle(go.nil)
OK
`),
	})
}

func TestBindCgoPackage(t *testing.T) {
	t.Parallel()
	path := "_examples/cgo"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`cgo.doc: '\nPackage cgo tests bindings of CGo-based packages.\n\n'
cgo.Hi()= 'hi from go\n'
cgo.Hello(you)= 'hello you from go\n'
OK
`),
	})
}

func TestPyErrors(t *testing.T) {
	t.Parallel()
	path := "_examples/pyerrors"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`Divide by zero.
pyerrors.Div(5, 2) = 2
Empty string value.
pyerrors.NewMyString("hello") = "hello"
OK
`),
	})
}

func TestBuiltinArrays(t *testing.T) {
	t.Parallel()
	path := "_examples/arrays"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`Python list: [1, 2, 3, 4]
Go array:  arrays.Array_4_int len: 4 handle: 1 [1, 2, 3, 4]
arrays.IntSum from Go array: 10
OK
`),
	})
}

func TestBuiltinSlices(t *testing.T) {
	t.Parallel()
	path := "_examples/slices"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`0: S0
1: S1
2: S2
S0
S1
Python list: [1, 2, 3, 4]
Go slice:  go.Slice_int len: 4 handle: 1 [1, 2, 3, 4]
slices.IntSum from Python list: 10
slices.IntSum from Go slice: 10
unsigned slice elements: 1 2 3 4
signed slice elements: -1 -2 -3 -4
struct slice:  slices.Slice_Ptr_slices_S len: 3 handle: 11 [slices.S{Name=S0, handle=12}, slices.S{Name=S1, handle=13}, slices.S{Name=S2, handle=14}]
struct slice[0]:  slices.S{Name=S0, handle=15}
struct slice[1]:  slices.S{Name=S1, handle=16}
struct slice[2].Name:  S2
[][]bool working as expected
OK
`),
	})
}

func TestBuiltinMaps(t *testing.T) {
	t.Parallel()
	path := "_examples/maps"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`map a[1]: 3.0
map a[2]: 5.0
2 in map: True
3 in map: False
maps.Sum from Go map: 8.0
map b: {1: 3.0, 2: 5.0}
maps.Sum from Python dictionary: 8.0
maps.Keys from Go map: go.Slice_int len: 2 handle: 3 [1, 2]
maps.Values from Go map: go.Slice_float64 len: 2 handle: 4 [3.0, 5.0]
maps.Keys from Python dictionary: go.Slice_int len: 2 handle: 6 [1, 2]
maps.Values from Python dictionary: go.Slice_float64 len: 2 handle: 8 [3.0, 5.0]
deleted 1 from a: maps.Map_int_float64 len: 1 handle: 1 {2=5.0, }
OK
`),
	})
}

func TestBindStrings(t *testing.T) {
	t.Parallel()
	path := "_examples/gostrings"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`S1 = S1
GetString() = MyString
OK
`),
	})
}

func TestBindRename(t *testing.T) {
	t.Parallel()
	path := "_examples/rename"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: []string{"-rename"},
		want: []byte(`say_hi_fn(): hi
MyStruct().say_something(): something
MyStruct.auto_renamed_property.__doc__: I should be renamed to auto_renamed_property
		when generated with -rename flag
MyStruct.custom_name.__doc__: I should be renamed to custom_name with the custom option
OK
`),
	})
}

func TestLot(t *testing.T) {
	t.Parallel()
	path := "_examples/lot"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`l.SomeString : some string
l.SomeInt : 1337
l.SomeFloat : 1337.1337
l.SomeBool : True
l.SomeListOfStrings: go.Slice_string len: 4 handle: 2 [some, list, of, strings]
l.SomeListOfInts: go.Slice_int64 len: 4 handle: 3 [6, 2, 9, 1]
l.SomeListOfFloats: go.Slice_float64 len: 4 handle: 4 [6.6, 2.2, 9.9, 1.1]
l.SomeListOfBools: go.Slice_bool len: 4 handle: 5 [True, False, True, False]
OK
`),
	})
}

func TestSlicePtr(t *testing.T) {
	t.Parallel()
	path := "_examples/sliceptr"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`sliceptr.sliceptr_IntVector len: 3 handle: 1 [1, 2, 3]
sliceptr.sliceptr_IntVector len: 4 handle: 1 [1, 2, 3, 4]
sliceptr.sliceptr_StrVector len: 4 handle: 2 [1, 2, 3, 4]
OK
`),
	})
}

func TestUnicode(t *testing.T) {
	t.Parallel()
	path := "_examples/unicode"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`encoding.HandleString(unicodestr) -> Python Unicode string 🐱
encoding.GetString() -> Go Unicode string 🐱
OK
`),
	})
}

func TestPYGC(t *testing.T) {
	t.Parallel()
	path := "_examples/gopygc"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`0
3
0
3
5
6
7
8
5
3
2
1
0
1
0
1
1
1
0
OK
`),
	})
}

func TestCStrings(t *testing.T) {
	t.Parallel()
	path := "_examples/cstrings"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`gofnString leaked:  False
gofnStruct leaked:  False
gofnNestedStruct leaked:  False
gofnSlice leaked:  False
gofnMap leaked:  False
OK
`),
	})
}

// TestGilString is a regression test for the multi-runtime crash (issue #370).
// It replicates the exact reproduction from the issue report: two separately-built
// gopy extensions (gilstring and simple) loaded in the same Python process, with
// calls interleaved in a loop of 5000 iterations.
func TestGilString(t *testing.T) {
	t.Parallel()
	backends := []string{"py3"}
	for _, be := range backends {
		vm, ok := testBackends[be]
		if !ok || vm == "" {
			t.Logf("Skipped testing backend %s for TestGilString\n", be)
			continue
		}
		t.Run(be, func(t *testing.T) {
			t.Parallel()
			cwd, _ := os.Getwd()

			workdir, err := os.MkdirTemp("", "gopy-")
			if err != nil {
				t.Fatalf("could not create workdir: %v", err)
			}
			defer os.RemoveAll(workdir)

			gilDir := filepath.Join(workdir, "gilstring")
			if err := os.MkdirAll(gilDir, 0700); err != nil {
				t.Fatalf("could not create gilstring subdir: %v", err)
			}
			writeGoMod(t, cwd, gilDir)
			if err := runGopy([]string{"build", "-vm=" + vm, "-output=" + gilDir, "./_examples/gilstring"}); err != nil {
				t.Fatalf("error building gilstring: %v", err)
			}

			simpleDir := filepath.Join(workdir, "simple")
			if err := os.MkdirAll(simpleDir, 0700); err != nil {
				t.Fatalf("could not create simple subdir: %v", err)
			}
			writeGoMod(t, cwd, simpleDir)
			if err := runGopy([]string{"build", "-vm=" + vm, "-output=" + simpleDir, "./_examples/simple"}); err != nil {
				t.Fatalf("error building simple: %v", err)
			}

			tstDst := filepath.Join(workdir, "test.py")
			if err := copyCmd(filepath.Join(cwd, "_examples/gilstring/test.py"), tstDst); err != nil {
				t.Fatalf("error copying test.py: %v", err)
			}

			env := make([]string, len(testEnvironment))
			copy(env, testEnvironment)
			env = append(env, fmt.Sprintf("PYTHONPATH=%s", workdir))

			cmd := exec.Command(vm, "./test.py")
			cmd.Env = env
			cmd.Dir = workdir
			cmd.Stdin = os.Stdin
			buf, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("error running python module: err=%v\n%s", err, string(buf))
			}

			got := strings.Replace(string(buf), "\r\n", "\n", -1)
			want := "OK\n"
			if got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// TestComplexArgGIL is a regression test for the complex64/128 GIL-handling
// fix. A complex argument is converted with PyComplex_AsCComplex, which must
// run before gopy releases the GIL for the wrapped Go call. Exact `complex`
// values cannot catch a regression, since converting one is a plain struct
// read. The test passes floats and ints instead. Converting those runs
// Python code, so the generated module segfaults if the conversion runs
// after the GIL is released. The return-side conversion
// (complex*GoToPy) takes the GIL itself and is not what this test covers.
func TestComplexArgGIL(t *testing.T) {
	t.Parallel()
	testExampleScript(t, "TestComplexArgGIL", "_examples/simple", "test_complex_args.py")
}

// TestCallbackRvalGIL is a regression test for the GIL handling of a Python
// callback's return value. The generated wrapper (see addSignatureType in
// bind/symbols.go) must convert that value to Go and release it before
// PyGILState_Release. The test checks both:
//   - a float64 callback that returns an int makes PyFloat_AsDouble run
//     int.__float__, which segfaults if the GIL is already released;
//   - a callback that keeps returning the same float must not raise that
//     float's refcount, which it does if the result is never decref'd; nor
//     may one with no result raise the refcount of what it returns;
//   - a result that fails to convert gets reported, not left pending;
//   - a callback that raises gives Go the zero value, rather than converting
//     a NULL result (a SystemError, or a segfault for a string).
func TestCallbackRvalGIL(t *testing.T) {
	t.Parallel()
	testExampleScript(t, "TestCallbackRvalGIL", "_examples/callbacks", "test_callback_rval.py")
}

// testExampleScript builds the example package at pkgPath, runs script (a
// file in that package's directory) against it with every test backend, and
// expects it to print exactly "OK".
func testExampleScript(t *testing.T, testName, pkgPath, script string) {
	backends := []string{"py3"}
	for _, be := range backends {
		vm, ok := testBackends[be]
		if !ok || vm == "" {
			t.Logf("Skipped testing backend %s for %s\n", be, testName)
			continue
		}
		t.Run(be, func(t *testing.T) {
			t.Parallel()
			cwd, _ := os.Getwd()

			workdir, err := os.MkdirTemp("", "gopy-")
			if err != nil {
				t.Fatalf("could not create workdir: %v", err)
			}
			defer os.RemoveAll(workdir)

			writeGoMod(t, cwd, workdir)
			if err := runGopy([]string{"build", "-vm=" + vm, "-output=" + workdir, "-package-prefix", "", "./" + pkgPath}); err != nil {
				t.Fatalf("error building %s: %v", pkgPath, err)
			}

			if err := copyCmd(filepath.Join(cwd, pkgPath, script), filepath.Join(workdir, script)); err != nil {
				t.Fatalf("error copying %s: %v", script, err)
			}

			env := make([]string, len(testEnvironment))
			copy(env, testEnvironment)
			env = append(env, fmt.Sprintf("PYTHONPATH=%s", workdir))

			cmd := exec.Command(vm, "./"+script)
			cmd.Env = env
			cmd.Dir = workdir
			cmd.Stdin = os.Stdin
			buf, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("error running python module: err=%v\n%s", err, string(buf))
			}

			got := strings.Replace(string(buf), "\r\n", "\n", -1)
			want := "OK\n"
			if got != want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestPackagePrefix(t *testing.T) {
	t.Parallel()
	path := "_examples/package/mypkg"
	testPkg(t, pkg{
		path:      path,
		lang:      features[path],
		cmd:       "build",
		outputdir: "mypkg",
		pkgprefix: ".",
		testdir:   ".",
		want: []byte(`mypkg.mypkg.SayHello()...
Hello
OK
`),
	})
}

func TestPkgConflict(t *testing.T) {
	t.Parallel()
	path := "_examples/pkgconflict"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`17 items are made of wool
42 items are made of hyperlinks
2 items are made of fuzz
`),
	})
}

// see notes in _examples/osfile/test.py for why this doesn't work..
// leaving here for now in case someone wants to follow-up and make it work..
//
// func TestOsFile(t *testing.T) {
// 	path := "_examples/osfile"
// 	testPkg(t, pkg{
// 		path:   path,
// 		lang:   features[path],
// 		cmd:    "pkg",
// 		extras: []string{"os"},
// 		want: []byte(`yeah..
// OK
// `),
// 	})
// }

func TestBindVariadic(t *testing.T) {
	t.Parallel()
	path := "_examples/variadic"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`NonVariadic 1+[2+3+4]+5 = 15
Variadic 1+2+3+4+5 = 15
Variadic Struct s(1)+s(2)+s(3) = 6
Variadic InterFace i(1)+i(2)+i(3) = 6
Type OK
`),
	})
}

func TestCallbackResult(t *testing.T) {
	t.Parallel()
	path := "_examples/gopy_r"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`Apply(seven) = 7
Halve(even) = True
Halve(odd) = False
Twice(inc) = 6
`),
	})
}

func TestComplexFuncs(t *testing.T) {
	t.Parallel()
	path := "_examples/complexfuncs"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`n.Scale(1+2j) = (3+6j)
n.Scale(c=2j) = 6j
n.Scale64(0.5-1j) = (1.5-3j)
n.Offset(1j, 1, 2) = (4+3j)
n.Inverse(1j) = -3j
n.Inverse(0) raised RuntimeError: zero has no inverse
n.Describe(1-1j) = 3:(1-1i)
Mixed(2, 1+1j) = (2+2j)
Mixed(n=3, c=1j) = 3j
Abs2(3+4j) = 25.0
FromParts(1.5, -2) = (1.5-2j)
Divide(4+2j, 2) = (2+1j)
Divide(1, 0) raised RuntimeError: division by zero
Check(2) passed
Check(1j) raised RuntimeError: not real: (0+1i)
Last() = (5-6j)
Sum() = 0j
Sum(1j, 2, 3+1j) = (5+2j)
Parts(1+1j, 2) = (3+1j)
Parts(c=1j, c_re=0.5) = (0.5+1j)
`),
	})
}

func TestPacket(t *testing.T) {
	t.Parallel()
	path := "_examples/packet"
	testPkg(t, pkg{
		path:   path,
		lang:   features[path],
		cmd:    "build",
		extras: nil,
		want: []byte(`GoPacketToBytes(3, p) = 3/ping:7
GoPacketToBytes(shieldID=4, packet=p) = 4/ping:7
PingID(p) = 7
Double(21) = 42
p.Add(3) = 10
Double(packet=5) = 10
p.Add(packet=1) = 8
Apply(4, square) = 16
Apply(n=2, packet=inc) = 3
Conj(1+2j) = (1-2j)
Conj(packet=3-4j) = (3+4j)
p.Scale(1+1j) = (7+7j)
p.Scale(packet=2j) = 14j
Sum() = 0
Sum(1, 2, 3) = 6
NewPingFrom(9).ID = 9
NewPingFrom(packet=11).ID = 11
Echo('hi') = echo:hi
Echo(packet='yo') = echo:yo
Len([1, 2, 3]) = 3
Len(packet=[]) = 0
Lookup(m, 'b') = 2
Lookup(packet=m, key='a') = 1
Check(5) = 5
Check(packet=-1) raised RuntimeError: negative packet -1
Describe('x') = describe:x
Describe(packet='y') = describe:y
DescribeHandle(p) = ping:7
DescribeHandle(packet=p) = ping:7
p.Merge(q) = 12
p.Merge(packet=q) = 12
p.Visit: ID = 7
p.Shadow(1, 2, 3) = 13
p.Shadow(vifc=1, gopyh=1, reflect=1) = 10
Fallible(3, 5) = 15
Fallible(cret=-1) raised RuntimeError: negative cret -1
Premarshal(1+1j) = (2+2j)
Premarshal(_premarshal0=2j) = 4j
Count([1, 2]) = 2
Combine(sub) = -1
Invoke(len+n) = 12
Inspect: v = hi, n = 8
Inspect(inspect) = 8
Tally(tens) = 25
Relay(lens) = 23
`),
	})
}

// Generate / verify SUPPORT_MATRIX.md from features map.
func TestCheckSupportMatrix(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	buf.WriteString("# Support matrix\n")
	buf.WriteString(`
NOTE: File auto-generated by TestCheckSupportMatrix in main_test.go. Please
don't modify manually.

`)

	// Generate
	// - sorted list of features
	// - sorted list of backends
	// - a map of feature to available backends
	var featuresSorted []string
	var allBackendsSorted []string
	featureToBackendMap := make(map[string]map[string]bool)
	allBackends := make(map[string]bool)
	for feature, backends := range features {
		featuresSorted = append(featuresSorted, feature)
		featureToBackendMap[feature] = make(map[string]bool)
		for _, backend := range backends {
			featureToBackendMap[feature][backend] = true
			allBackends[backend] = true
		}
	}
	for backend, _ := range allBackends {
		allBackendsSorted = append(allBackendsSorted, backend)
	}
	sort.Strings(featuresSorted)
	sort.Strings(allBackendsSorted)

	// Write the table header and the line separating header and rows.
	fmt.Fprintf(&buf, "Feature |%s\n", strings.Join(allBackendsSorted, " | "))
	var tableDelimiters []string
	for i := 0; i <= len(allBackendsSorted); i++ {
		tableDelimiters = append(tableDelimiters, "---")
	}
	buf.WriteString(strings.Join(tableDelimiters, " | "))
	buf.WriteString("\n")

	// Write the actual rows of the support matrix.
	for _, feature := range featuresSorted {
		var cells []string
		cells = append(cells, feature)
		for _, backend := range allBackendsSorted {
			if featureToBackendMap[feature][backend] {
				cells = append(cells, "yes")
			} else {
				cells = append(cells, "no")
			}
		}
		buf.WriteString(strings.Join(cells, " | "))
		buf.WriteString("\n")
	}

	if os.Getenv("GOPY_GENERATE_SUPPORT_MATRIX") == "1" {
		err := os.WriteFile("SUPPORT_MATRIX.md", buf.Bytes(), 0644)
		if err != nil {
			log.Fatalf("Unable to write SUPPORT_MATRIX.md")
		}
		return
	}

	src, err := os.ReadFile("SUPPORT_MATRIX.md")
	if err != nil {
		log.Fatalf("Unable to read SUPPORT_MATRIX.md")
	}

	msg := `
This is a test case to verify the support matrix. This test is likely failing
because the map features has been updated and the
auto-generated file SUPPORT_MATRIX.md hasn't been updated. Please run 'go test'
with environment variable GOPY_GENERATE_SUPPORT_MATRIX=1 to regenerate
SUPPORT_MATRIX.md and commit the changes to SUPPORT_MATRIX.md onto git.
`
	if bytes.Compare(buf.Bytes(), src) != 0 {
		t.Fatalf(msg)
	}
}

type pkg struct {
	path      string
	lang      []string
	cmd       string
	outputdir string
	pkgprefix string
	testdir   string
	extras    []string
	want      []byte
	// make runs the generated Makefile's build target after cmd (gen)
	make bool
}

func testPkg(t *testing.T, table pkg) {
	backends := []string{"py3"}
	// backends := table.lang // todo: enabling py2 testing requires separate "want" output
	for _, be := range backends {
		fmt.Printf("looping over backends: %s in %s\n", be, backends)
		vm, ok := testBackends[be]
		if !ok || vm == "" {
			// backend not available.
			t.Logf("Skipped testing backend %s for %s\n", be, table.path)
			continue
		}
		switch be {
		case "py3":
			t.Run(be, func(t *testing.T) {
				t.Parallel()
				testPkgBackend(t, vm, table)
			})
		default:
			t.Errorf("invalid backend name %q", be)
		}
	}
}

func writeGoMod(t *testing.T, pkgDir, tstDir string) {
	template := `
module dummy

require github.com/go-python/gopy v0.0.0
replace github.com/go-python/gopy => %s
`
	contents := fmt.Sprintf(template, pkgDir)
	if err := os.WriteFile(filepath.Join(tstDir, "go.mod"), []byte(contents), 0666); err != nil {
		t.Fatalf("failed to write go.mod file: %v", err)
	}
}

func testPkgBackend(t *testing.T, pyvm string, table pkg) {
	curPkgPath := reflect.TypeOf(table).PkgPath()
	_, pkgNm := filepath.Split(table.path)
	cwd, _ := os.Getwd()
	workdir, err := os.MkdirTemp("", "gopy-")
	if err != nil {
		t.Fatalf("[%s:%s]: could not create workdir: %v\n", pyvm, table.path, err)
	}
	genPkgDir := workdir
	if table.outputdir != "" {
		genPkgDir = filepath.Join(workdir, table.outputdir)
		fmt.Printf("pyvm: %s making temp output dir: %s\n", pyvm, genPkgDir)
		err = os.MkdirAll(genPkgDir, 0700)
		if err != nil {
			t.Fatalf("[%s:%s]: could not create temp output dir: %v\n", pyvm, table.path, err)
		}
	}
	defer os.RemoveAll(workdir)

	env := make([]string, len(testEnvironment))
	copy(env, testEnvironment)
	env = append(env, fmt.Sprintf("PYTHONPATH=%s", workdir))

	writeGoMod(t, cwd, genPkgDir)

	// fmt.Printf("building in work dir: %s\n", workdir)
	fpath := "./" + table.path
	if table.cmd != "build" && table.cmd != "gen" { // non-build cases end up inside the working dir -- need a global import path
		fpath = filepath.Join(curPkgPath, table.path)
	}
	args := []string{table.cmd, "-vm=" + pyvm, "-output=" + genPkgDir, "-package-prefix", table.pkgprefix}
	if table.extras != nil {
		args = append(args, table.extras...)
	}
	args = append(args, fpath)
	fmt.Printf("run cmd: %s\n", args)
	err = runGopy(args)
	if err != nil {
		t.Fatalf("[%s:%s]: error running gopy-build: %v\n", pyvm, table.path, err)
	}

	if table.make {
		fmt.Printf("running make build\n")
		cmd := exec.Command("make", "build")
		cmd.Dir = genPkgDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("[%s:%s]: error running make build: %v\n%s", pyvm, table.path, err, out)
		}
	}

	// fmt.Printf("copying test.py\n")
	tstDir := genPkgDir
	if table.cmd != "build" && table.cmd != "gen" {
		tstDir = filepath.Join(workdir, pkgNm)
	}
	if table.testdir != "" {
		tstDir = filepath.Join(workdir, table.testdir)
	}
	tstSrc := filepath.Join(filepath.Join(cwd, table.path), "test.py")
	tstDst := filepath.Join(tstDir, "test.py")
	err = copyCmd(tstSrc, tstDst)
	if err != nil {
		t.Fatalf("[%s:%s]: error copying 'test.py' from: %s to: %s: %v\n", pyvm, table.path, tstSrc, tstDst, err)
	}

	fmt.Printf("running %s test.py\n", pyvm)
	cmd := exec.Command(pyvm, "./test.py")
	cmd.Env = env
	cmd.Dir = tstDir
	cmd.Stdin = os.Stdin
	buf, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf(
			"[%s:%s]: error running python module: err=%v\n%v\n",
			pyvm, table.path,
			err,
			string(buf),
		)
	}

	var (
		got  = strings.Replace(string(buf), "\r\n", "\n", -1)
		want = strings.Replace(string(table.want), "\r\n", "\n", -1)
	)
	if !reflect.DeepEqual(got, want) {
		diffTxt := ""
		diffBin, diffErr := exec.LookPath("diff")
		if diffErr == nil {
			wantFile, wantErr := os.Create(filepath.Join(workdir, "want.txt"))
			if wantErr == nil {
				wantFile.Write([]byte(want))
				wantFile.Close()
			}
			gotFile, gotErr := os.Create(filepath.Join(workdir, "got.txt"))
			if gotErr == nil {
				gotFile.Write([]byte(got))
				gotFile.Close()
			}
			if gotErr == nil && wantErr == nil {
				cmd = exec.Command(diffBin, "-urN",
					wantFile.Name(),
					gotFile.Name(),
				)
				diff, _ := cmd.CombinedOutput()
				diffTxt = string(diff) + "\n"
			}
			t.Fatalf("[%s:%s]: error running python module:\n%s",
				pyvm, table.path,
				diffTxt,
			)
		}

		t.Fatalf("[%s:%s]: error running python module:\ngot:\n%s\n\nwant:\n%s\n[%s:%s] diff:\n%s",
			pyvm, table.path,
			got, want,
			pyvm, table.path,
			diffTxt,
		)
	}

}

// gopyExe is the gopy binary TestMain builds, which the tests run as a
// separate process, rather than calling run in this one: the generator
// keeps its state in package variables (bind.Packages, the symbol tables,
// thePyGen) and gopy build changes the process's working directory, so
// in-process runs can't overlap.
var gopyExe string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gopy-bin-")
	if err != nil {
		log.Fatal(err)
	}
	gopyExe = filepath.Join(dir, "gopy")
	if runtime.GOOS == "windows" {
		gopyExe += ".exe"
	}
	build := exec.Command("go", "build", "-o", gopyExe, ".")
	// Under go test -cover with -test.gocoverdir (see the Makefile's cover
	// target), gopy writes its own coverage there too, to be merged with
	// the test binary's.
	flag.Parse()
	if f := flag.Lookup("test.gocoverdir"); testing.CoverMode() != "" && f != nil && f.Value.String() != "" {
		build.Args = []string{"go", "build", "-cover", "-covermode=" + testing.CoverMode(), "-coverpkg=./...", "-o", gopyExe, "."}
		os.Setenv("GOCOVERDIR", f.Value.String())
	}
	if out, err := build.CombinedOutput(); err != nil {
		log.Fatalf("building gopy: %v\n%s", err, out)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Remove(cgoLDFlagsLib)
	os.Exit(code)
}

// runGopy runs gopy with args, in the current directory.
func runGopy(args []string) error {
	out, err := exec.Command(gopyExe, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("gopy %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return nil
}
