// Copyright 2015-present, The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package packet exercises parameters named after their package, which the
// generated cgo wrappers use to qualify calls (issue #381).
package packet

import (
	"bytes"
	"fmt"
)

type Packet interface {
	Marshal(w *bytes.Buffer)
}

type Ping struct {
	ID int
}

func NewPing(id int) *Ping {
	return &Ping{ID: id}
}

func (p *Ping) Marshal(w *bytes.Buffer) {
	fmt.Fprintf(w, "ping:%d", p.ID)
}

// GoPacketToBytes is the function from issue #381: an interface-typed
// parameter named after the package.
func GoPacketToBytes(shieldID int, packet Packet) ([]byte, error) {
	buf := bytes.NewBuffer([]byte{})
	fmt.Fprintf(buf, "%d/", shieldID)
	packet.Marshal(buf)
	return buf.Bytes(), nil
}

// PingID takes a struct-typed parameter named after the package.
func PingID(packet *Ping) int {
	return packet.ID
}

// Double takes a basic-typed parameter named after the package.
func Double(packet int) int {
	return 2 * packet
}

// Add takes a parameter named after the package, on a method.
func (p *Ping) Add(packet int) int {
	return p.ID + packet
}

// Apply takes a callback parameter named after the package.
func Apply(n int, packet func(i int) int) int {
	return packet(n)
}

// Conj takes a complex parameter named after the package, which is
// marshalled before the GIL is released.
func Conj(packet complex128) complex128 {
	return complex(real(packet), -imag(packet))
}

// Scale takes a complex parameter named after the package, on a method.
func (p *Ping) Scale(packet complex128) complex128 {
	return complex(float64(p.ID), 0) * packet
}

// ScaleReal is Scale's counterpart that every backend binds: a float
// parameter named after the package, on a method.
func (p *Ping) ScaleReal(packet float64) float64 {
	return float64(p.ID) * packet
}

// Sum takes a variadic parameter named after the package.
func Sum(packet ...int) int {
	total := 0
	for _, v := range packet {
		total += v
	}
	return total
}

// NewPingFrom is a constructor taking a parameter named after the package.
func NewPingFrom(packet int) *Ping {
	return &Ping{ID: packet}
}

// Echo takes a string parameter named after the package.
func Echo(packet string) string {
	return "echo:" + packet
}

// Len takes a slice parameter named after the package.
func Len(packet []int) int {
	return len(packet)
}

// Lookup takes a map parameter named after the package.
func Lookup(packet map[string]int, key string) int {
	return packet[key]
}

// Check takes a parameter named after the package and returns an error.
func Check(packet int) (int, error) {
	if packet < 0 {
		return 0, fmt.Errorf("negative packet %d", packet)
	}
	return packet, nil
}

// Describe takes an empty interface parameter named after the package.
func Describe(packet interface{}) string {
	return fmt.Sprintf("describe:%v", packet)
}

// gopy:interface=handle
// DescribeHandle takes an empty interface parameter named after the package,
// passed as a handle.
func DescribeHandle(packet interface{}) string {
	if p, ok := packet.(*Ping); ok {
		return fmt.Sprintf("ping:%d", p.ID)
	}
	return fmt.Sprintf("%T", packet)
}

// Merge takes a parameter named after the package whose type is the
// package's own struct.
func (p *Ping) Merge(packet *Ping) int {
	return p.ID + packet.ID
}

// Visit takes a callback whose handle-typed parameter is named after the
// package.
func (p *Ping) Visit(f func(packet *Ping)) {
	f(p)
}

// Shadow takes parameters named after identifiers the generated wrapper uses.
func (p *Ping) Shadow(vifc, gopyh, reflect int) int {
	return p.ID + vifc + gopyh + reflect
}

// Fallible takes parameters named after the wrapper's locals and returns an
// error.
func Fallible(cret, _saved_thread int) (int, error) {
	if cret < 0 {
		return 0, fmt.Errorf("negative cret %d", cret)
	}
	return cret * _saved_thread, nil
}

// Premarshal takes a complex parameter named after the variable it is
// marshalled into.
func Premarshal(_premarshal0 complex128) complex128 {
	return 2 * _premarshal0
}

// Count takes a slice parameter named after the helper that converts it.
func Count(deptrFromHandle_Slice_int []int) int {
	return len(deptrFromHandle_Slice_int)
}

// Combine takes a callback whose parameters are named after the locals of
// the closure that wraps it.
func Combine(f func(_fun_arg, _gstate int) int) int {
	return f(3, 4)
}

// Invoke takes a callback whose string parameter is renamed (char is a C
// keyword) to a name whose C string temporary is another parameter's name.
func Invoke(f func(char string, _c_char int64) int) int {
	return f("hello", 7)
}

// Inspect takes a callback whose empty interface parameter has the name of
// its C string temporary next to it.
func Inspect(f func(v interface{}, _cv int64) int) int {
	return f("hi", 8)
}

// Tally takes a callback with a result whose parameters are named after the
// result of the closure that wraps it.
func Tally(f func(_r, gopy_r int) int) int {
	return f(2, 5)
}

// Relay takes a callback whose string parameters make C string temporaries
// named after the callback's function pointer and handle.
func Relay(f func(bfp_f, bh_f string) int) int {
	return f("ab", "cde")
}
