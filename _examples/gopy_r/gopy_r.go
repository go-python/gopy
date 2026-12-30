// Copyright 2015-present, The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package gopy_r has callbacks returning its own named types, so the
// generated closures refer to the package by name in their results.
package gopy_r

type N int

type B bool

func Apply(f func() N) int {
	return int(f())
}

func Halve(n int, f func(n int) B) bool {
	return bool(f(n))
}

// Twice takes a callback whose parameter is named after the package.
func Twice(f func(gopy_r int) N) int {
	return 2 * int(f(2))
}
