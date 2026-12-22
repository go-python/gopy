# Copyright 2015-present, The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import os

import packet, go

p = packet.NewPing(7)
print("GoPacketToBytes(3, p) = %s" % bytes(packet.GoPacketToBytes(3, p)).decode())
print("GoPacketToBytes(shieldID=4, packet=p) = %s" % bytes(packet.GoPacketToBytes(shieldID=4, packet=p)).decode())
print("PingID(p) = %d" % packet.PingID(p))
print("Double(21) = %d" % packet.Double(21))
print("p.Add(3) = %d" % p.Add(3))
print("Double(packet=5) = %d" % packet.Double(packet=5))
print("p.Add(packet=1) = %d" % p.Add(packet=1))
print("Apply(4, square) = %d" % packet.Apply(4, lambda i: i * i))
print("Apply(n=2, packet=inc) = %d" % packet.Apply(n=2, packet=lambda i: i + 1))
print("Conj(1+2j) = %s" % packet.Conj(1+2j))
print("Conj(packet=3-4j) = %s" % packet.Conj(packet=3-4j))
print("p.ScaleReal(1.5) = %s" % p.ScaleReal(1.5))
print("p.ScaleReal(packet=0.5) = %s" % p.ScaleReal(packet=0.5))
if os.environ.get("GOPY_BACKEND") in ("cffi", "pybind11", "nanobind"):
    assert not hasattr(p, "Scale")
else:
    assert p.Scale(1+1j) == 7+7j
    assert p.Scale(packet=2j) == 14j
print("Sum() = %d" % packet.Sum())
print("Sum(1, 2, 3) = %d" % packet.Sum(1, 2, 3))
print("NewPingFrom(9).ID = %d" % packet.NewPingFrom(9).ID)
print("NewPingFrom(packet=11).ID = %d" % packet.NewPingFrom(packet=11).ID)
print("Echo('hi') = %s" % packet.Echo("hi"))
print("Echo(packet='yo') = %s" % packet.Echo(packet="yo"))
print("Len([1, 2, 3]) = %d" % packet.Len(go.Slice_int([1, 2, 3])))
print("Len(packet=[]) = %d" % packet.Len(packet=go.Slice_int([])))
m = packet.Map_string_int({"a": 1, "b": 2})
print("Lookup(m, 'b') = %d" % packet.Lookup(m, "b"))
print("Lookup(packet=m, key='a') = %d" % packet.Lookup(packet=m, key="a"))
print("Check(5) = %d" % packet.Check(5))
try:
    packet.Check(packet=-1)
except Exception as e:
    print("Check(packet=-1) raised %s: %s" % (type(e).__name__, e))
print("Describe('x') = %s" % packet.Describe("x"))
print("Describe(packet='y') = %s" % packet.Describe(packet="y"))
print("DescribeHandle(p) = %s" % packet.DescribeHandle(p))
print("DescribeHandle(packet=p) = %s" % packet.DescribeHandle(packet=p))
q = packet.NewPing(5)
print("p.Merge(q) = %d" % p.Merge(q))
print("p.Merge(packet=q) = %d" % p.Merge(packet=q))

def visit(handle):
    print("p.Visit: ID = %d" % packet.Ping(handle=handle).ID)

p.Visit(visit)
print("p.Shadow(1, 2, 3) = %d" % p.Shadow(1, 2, 3))
print("p.Shadow(vifc=1, gopyh=1, reflect=1) = %d" % p.Shadow(vifc=1, gopyh=1, reflect=1))
print("Fallible(3, 5) = %d" % packet.Fallible(3, 5))
try:
    packet.Fallible(cret=-1, _saved_thread=1)
except Exception as e:
    print("Fallible(cret=-1) raised %s: %s" % (type(e).__name__, e))
print("Premarshal(1+1j) = %s" % packet.Premarshal(1+1j))
print("Premarshal(_premarshal0=2j) = %s" % packet.Premarshal(_premarshal0=2j))
print("Count([1, 2]) = %d" % packet.Count(go.Slice_int([1, 2])))
print("Combine(sub) = %d" % packet.Combine(lambda a, b: a - b))
print("Invoke(len+n) = %d" % packet.Invoke(lambda s, n: len(s) + n))

def inspect(v, n):
    print("Inspect: v = %s, n = %d" % (v, n))
    return n

print("Inspect(inspect) = %d" % packet.Inspect(inspect))
print("Tally(tens) = %d" % packet.Tally(lambda a, b: 10 * a + b))
print("Relay(lens) = %d" % packet.Relay(lambda a, b: 10 * len(a) + len(b)))
