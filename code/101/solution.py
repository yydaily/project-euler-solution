degree = 10
last = [0] * degree
total = 0
for k in range(1, degree + 1):
    value = 1
    for _ in range(degree):
        value = 1 - k * value

    # The next prediction is the sum of the updated right edge.
    for j in range(k):
        last[j], value = value, value - last[j]
    total += sum(last)
print(total)
