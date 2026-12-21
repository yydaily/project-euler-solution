def solve(a, b):
    counts = [0]*(a+1)
    sums = [0]*(a+1)
    counts[a] = 1  # Empty selection of positive positions.
    for i in range(1, b):
        count = total = 0
        for j in range(a, 0, -1):
            x = a*b-i*a-j*b
            old_count, old_sum = counts[j], sums[j]
            if x > 0:
                counts[j] += count
                sums[j] += total + count*x
            count += old_count
            total += old_sum
    return sum(sums)


if __name__ == "__main__":
    print(solve(19, 53))
