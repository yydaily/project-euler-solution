def solve(n, p):
    p = min(p, 1 - p)
    q = 1 - p
    deficit = 0.0
    if 4*n*(0.5-p)**2 < 40:
        # Probability of the weaker side winning by one point.
        prob = p
        for i in range(1, n):
            prob *= 2*p*q*(2*i-1)/i
        for j in range(n-1, -1, -1):
            deficit += (n-j) * prob
            if j:
                prob *= j / ((n+j-1)*q)
    return (q*(2*n+1) - n + deficit) / (q*(2*n+1))


if __name__ == "__main__":
    print(f"{solve(10**11, 0.4999):.10f}")
