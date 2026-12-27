# Copyright 2020 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# py2/py3 compat
from __future__ import print_function

import cstrings
import gc
import os
import sys

if sys.platform == 'win32':
    import psutil
elif not sys.platform.startswith('linux'):
    import subprocess

verbose = False
size = 16384         # bytes in each string
iterations = 2000    # calls per round
warmup_rounds = 3    # let the allocators reach a steady state first
measured_rounds = 10


def gofnString():
    return cstrings.StringValue("a", size)


def gofnStruct():
    s = cstrings.StringInStruct("a", size)
    return s.V


def gofnNestedStruct():
    s = cstrings.StringInNestedStruct("a", size)
    return s.S.V


def gofnSlice():
    s = cstrings.StringSlice("a", size)
    return s[0]


def gofnMap():
    m = cstrings.StringMap("a", size)
    return m["a"]


def current_memory():
    """Return the bytes of memory this process has resident right now.

    Not resource.getrusage's ru_maxrss: that is the peak, which never goes
    down, so a passing spike would look like a leak.  (Its unit also varies:
    bytes on macOS, KB on Linux.)
    """
    if sys.platform == 'win32':
        return psutil.Process().memory_info().rss
    if sys.platform.startswith('linux'):
        with open('/proc/self/statm') as f:
            return int(f.read().split()[1]) * os.sysconf('SC_PAGE_SIZE')
    # macOS, BSD: the standard library only offers the peak.  ps reports KB.
    out = subprocess.check_output(['ps', '-o', 'rss=', '-p', str(os.getpid())])
    return int(out) * 1024


def run_rounds(fn, rounds):
    for _ in range(rounds):
        # hold a whole round's results at once, then drop them
        t = [fn() for _ in range(iterations)]
        del t
        gc.collect()


# If each call leaks its string, memory grows by all of this.  Memory that is
# merely not returned to the OS yet amounts to a round or two, however many
# rounds are run, so half of it separates the two with room on both sides.
threshold = size * iterations * measured_rounds // 2

for fn in [gofnString, gofnStruct, gofnNestedStruct,  gofnSlice, gofnMap]:
    run_rounds(fn, warmup_rounds)
    before = current_memory()
    run_rounds(fn, measured_rounds)
    after = current_memory()
    if verbose:
        print(fn.__name__, "before:", before, "after:", after,
              "growth:", after - before, "threshold:", threshold)

    leaked = (after - before) > threshold
    print(fn.__name__,  "leaked: ", leaked)


print("OK")
