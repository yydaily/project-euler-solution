from math import comb

n = 1000
budget = 2**n // 10**12
numerator = 0
for losses in range(n+1):
    take = min(budget, comb(n, losses))
    numerator += take * 2**losses * 3**(n-losses)
    budget -= take
    if not budget:
        break

denominator = 5**n
rounded = (numerator * 10**10 + denominator//2) // denominator
print(f"0.{rounded:010d}")
