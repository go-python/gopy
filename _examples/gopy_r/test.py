# Copyright 2015-present, The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import gopy_r

print("Apply(seven) = %d" % gopy_r.Apply(lambda: 7))
print("Halve(even) = %s" % gopy_r.Halve(4, lambda n: n % 2 == 0))
print("Halve(odd) = %s" % gopy_r.Halve(3, lambda n: n % 2 == 0))
print("Twice(inc) = %d" % gopy_r.Twice(lambda n: n + 1))
