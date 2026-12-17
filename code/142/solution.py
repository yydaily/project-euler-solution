from math import isqrt

# Both x+z and x-z are squares with square complements in A = x+y.
best = None
h = 1
while best is None or h * h < best:
    a = h * h
    legs = []
    for i in range(1, h):
        c = i * i
        if isqrt(a - c)**2 != a - c:
            continue
        for d in legs:
            b = c + d - a  # x-y
            if b > 0 and (c - d) % 2 == 0 and isqrt(b)**2 == b:
                total = a + (c - d) // 2
                if best is None or total < best:
                    best = total
        legs.append(c)
    h += 1
print(best)
