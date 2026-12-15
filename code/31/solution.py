target = 200
coins = (1, 2, 5, 10, 20, 50, 100, 200)
ways = [0] * (target + 1)
ways[0] = 1

# Count each combination once by processing denominations in order. Ascending amounts allow reuse.
for coin in coins:
    for amount in range(coin, target + 1):
        ways[amount] += ways[amount - coin]

print(ways[target])
