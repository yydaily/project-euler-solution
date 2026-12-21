def solve(a, b):
    if a == b:
        return 0.0
    s = a+b
    term = visits = 1.0
    for k in range(240):
        for i in range(1, a+1):
            term *= (s*k+i) / (2*(a*k+i))
        for i in range(1, b+1):
            term *= (s*k+a+i) / (2*(b*k+i))
        visits += term
    return 1 / visits


if __name__ == "__main__":
    print(f"{solve(89, 97):.9f}")
