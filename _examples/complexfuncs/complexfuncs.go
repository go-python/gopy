// Copyright 2015-present, The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package complexfuncs has complex64 and complex128 values in every position
// a function or method can take or return one.
package complexfuncs

import (
	"errors"
	"fmt"
)

type Num struct {
	ID int
}

func NewNum(id int) *Num {
	return &Num{ID: id}
}

func (n *Num) Scale(c complex128) complex128 {
	return complex(float64(n.ID), 0) * c
}

func (n *Num) Scale64(c complex64) complex64 {
	return complex(float32(n.ID), 0) * c
}

func (n *Num) Offset(c complex128, re, im float64) complex128 {
	return c + complex(re+float64(n.ID), im)
}

func (n *Num) Inverse(c complex128) (complex128, error) {
	if c == 0 {
		return 0, errors.New("zero has no inverse")
	}
	return complex(float64(n.ID), 0) / c, nil
}

func (n *Num) Describe(c complex128) string {
	return fmt.Sprintf("%d:%v", n.ID, c)
}

func Mixed(n int, c complex128) complex128 {
	return complex(float64(n), 0) * c
}

func Abs2(c complex128) float64 {
	return real(c)*real(c) + imag(c)*imag(c)
}

func FromParts(re, im float64) complex128 {
	return complex(re, im)
}

func Divide(a, b complex128) (complex128, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func Check(c complex64) error {
	if imag(c) != 0 {
		return fmt.Errorf("not real: %v", c)
	}
	return nil
}

var last complex128

func Store(c complex128) {
	last = c
}

func Last() complex128 {
	return last
}

func Sum(cs ...complex128) complex128 {
	var total complex128
	for _, c := range cs {
		total += c
	}
	return total
}

// Parts takes a parameter named after the real part its complex neighbor
// crosses as.
func Parts(c complex128, c_re float64) complex128 {
	return c + complex(c_re, 0)
}
