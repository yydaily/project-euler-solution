from math import isqrt

last = 1_000_003  # First prime above one million.
composite = bytearray(last // 2 + 1)
for p in range(3, isqrt(last) + 1, 2):
    if not composite[p // 2]:
        start = p * p // 2
        composite[start::p] = b'\x01' * ((last // 2 - start) // p + 1)

table = [0] * 1000
for r in range(1, 1000, 2):
    if r % 5:
        table[r] = pow(r, -1, 1000)

p1, scale, total = 5, 10, 0
for p2 in range(7, last + 1, 2):
    if composite[p2 // 2]:
        continue
    while scale <= p1:
        scale *= 10
    # 1 - p2*x*(2 - p2*x) = (1 - p2*x)^2 is divisible by 10^6.
    x = table[p2 % 1000]
    inv = x * (2 - p2 * x) % scale
    total += (p1 * inv % scale) * p2
    p1 = p2
print(total)
