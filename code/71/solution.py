LIMIT = 1_000_000

# 3d - 7n = 1 gives (n, d) = (2 + 3k, 5 + 7k).
k = (LIMIT - 5) // 7
print(2 + 3 * k)
