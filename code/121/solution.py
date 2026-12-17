turns = 15
max_red = (turns - 1) // 2
weights = [1] + [0] * max_red
denominator = 1
for t in range(1, turns + 1):
    denominator *= t + 1
    # Descending order keeps weights[r - 1] from the previous turn.
    for r in range(min(t, max_red), 0, -1):
        weights[r] += t * weights[r - 1]

print(denominator // sum(weights))
