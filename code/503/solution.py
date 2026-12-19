def solve(n):
    # Normalize the expected rank by n+1.
    value = 0.5
    for i in range(n-1, 0, -1):
        k = int(value*(i+1))
        if not k:
            break
        value -= (value-(k+1)/(2*(i+1)))*k/i
    return (n+1)*value


if __name__ == "__main__":
    print(f"{solve(10**6):.10f}")
