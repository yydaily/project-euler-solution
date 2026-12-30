n = 1000
budget = 2**n // 10**12
ways = 1
numerator = 0
for losses in range(n+1):
    # Both budget and ways include the factor 2**losses.
    numerator *= 3
    if ways >= budget:
        numerator = (numerator + budget) * 3**(n-losses)
        break
    numerator += ways
    budget = 2*(budget-ways)
    ways = ways*2*(n-losses)//(losses+1)

denominator = 5**n
rounded = (numerator * 10**10 + denominator//2) // denominator
print(f"0.{rounded:010d}")
