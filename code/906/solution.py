def solve(n):
    diagonal = total = 1.0
    for s in range(1, n):
        diagonal = (2*(n-s)*diagonal + 2*n)/(2*n-s)
        total += diagonal/(s+1)
    return total/n


if __name__ == "__main__":
    print(f"{solve(20000):.10f}")
