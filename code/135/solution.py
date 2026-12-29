from math import isqrt

limit = 1_000_000
# n is 0 or 3 modulo 4, so n // 2 uniquely identifies it.
count = bytearray(limit // 2)
increment = bytes(min(c + 1, 11) for c in range(256))
# u = 4d - y, so n = u(4d - u) and z = 3d - u > 0.
for u in range(1, isqrt(3 * limit - 1) + 1):
    min_d = u // 3 + 1
    first = u * (4 * min_d - u)
    start, step = first // 2, 2 * u
    count[start::step] = count[start::step].translate(increment)

print(count.count(10))
