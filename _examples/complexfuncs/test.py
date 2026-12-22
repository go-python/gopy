# Copyright 2015-present, The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import complexfuncs

n = complexfuncs.NewNum(3)
print("n.Scale(1+2j) = %s" % n.Scale(1+2j))
print("n.Scale(c=2j) = %s" % n.Scale(c=2j))
print("n.Scale64(0.5-1j) = %s" % n.Scale64(0.5-1j))
print("n.Offset(1j, 1, 2) = %s" % n.Offset(1j, 1, 2))
print("n.Inverse(1j) = %s" % n.Inverse(1j))
try:
    n.Inverse(0)
except Exception as e:
    print("n.Inverse(0) raised %s: %s" % (type(e).__name__, e))
print("n.Describe(1-1j) = %s" % n.Describe(1-1j))
print("Mixed(2, 1+1j) = %s" % complexfuncs.Mixed(2, 1+1j))
print("Mixed(n=3, c=1j) = %s" % complexfuncs.Mixed(n=3, c=1j))
print("Abs2(3+4j) = %s" % complexfuncs.Abs2(3+4j))
print("FromParts(1.5, -2) = %s" % complexfuncs.FromParts(1.5, -2))
print("Divide(4+2j, 2) = %s" % complexfuncs.Divide(4+2j, 2))
try:
    complexfuncs.Divide(1, 0)
except Exception as e:
    print("Divide(1, 0) raised %s: %s" % (type(e).__name__, e))
complexfuncs.Check(2)
print("Check(2) passed")
try:
    complexfuncs.Check(1j)
except Exception as e:
    print("Check(1j) raised %s: %s" % (type(e).__name__, e))
complexfuncs.Store(5-6j)
print("Last() = %s" % complexfuncs.Last())
print("Sum() = %s" % complexfuncs.Sum())
print("Sum(1j, 2, 3+1j) = %s" % complexfuncs.Sum(1j, 2, 3+1j))
print("Parts(1+1j, 2) = %s" % complexfuncs.Parts(1+1j, 2))
print("Parts(c=1j, c_re=0.5) = %s" % complexfuncs.Parts(c=1j, c_re=0.5))
