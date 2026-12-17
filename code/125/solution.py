limit = 10**8
palindromes = set()
i = 1
while i * i + (i + 1) ** 2 < limit:
    total = i * i
    j = i + 1
    while True:
        total += j * j
        if total >= limit:
            break
        digits = str(total)
        if digits == digits[::-1]:
            palindromes.add(total)
        j += 1
    i += 1

print(sum(palindromes))
