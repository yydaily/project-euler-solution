from math import isqrt

limit = 1_000_000
count = [0] * limit
# u = 4d - y, so n = u(4d - u) and z = 3d - u > 0.
for u in range(1, isqrt(3 * limit - 1) + 1):
    min_d = u // 3 + 1
    first = u * (4 * min_d - u)
    for n in range(first, limit, 4 * u):
        count[n] += 1

print(count.count(10))
