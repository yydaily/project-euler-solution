from math import gcd

limit = 20
# Every number in the lower half has a multiple in the upper half.
ans = limit
for i in range(limit - 1, limit // 2, -1):
    ans = ans // gcd(ans, i) * i

print(ans)
