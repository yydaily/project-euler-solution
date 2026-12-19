def solve(n, p):
    a, b = 0, 1
    for bit in bin(n)[2:]:
        c = a*(2*b-a) % p
        d = (a*a+b*b) % p
        a, b = (d, (c+d) % p) if bit == "1" else (c, d)

    # (a,b) = (F_n,F_{n+1})
    t = pow(2, n, p)
    sign = (-1)**(n % 2)
    num = ((b-a)*t-sign) % p
    den = (t*t-(2*b-a)*t+sign) % p
    return num*pow(den, -1, p) % p or p


if __name__ == "__main__":
    print(solve(10**18, 10**9+9))
