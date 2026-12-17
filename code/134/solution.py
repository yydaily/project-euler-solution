from math import isqrt

last = 1_000_003  # First prime above one million.
composite = bytearray(last + 1)
for p in range(2, isqrt(last) + 1):
    if not composite[p]:
        composite[p * p::p] = b'\x01' * ((last - p * p) // p + 1)

p1, scale, total = 5, 10, 0
for p2 in range(7, last + 1):
    if composite[p2]:
        continue
    while scale <= p1:
        scale *= 10
    prefix = (p2 - p1) * pow(scale, -1, p2) % p2
    total += prefix * scale + p1
    p1 = p2
print(total)
