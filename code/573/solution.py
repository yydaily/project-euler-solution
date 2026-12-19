def solve(n):
    term = total = 1.0
    for j in range(1, n):
        term *= (n - j) / n
        total += term
        if n * term < 1e-12:
            break
    return total


if __name__ == "__main__":
    print(f"{solve(10**6):.4f}")
