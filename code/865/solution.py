def solve(n):
    mod = 998244353
    inner = all_words = den = 1
    total = 0
    for k in range(1, n//3+1):
        # Keep a_k, b_k and the partial sum of b_k over a common denominator.
        scale = 2*k*(2*k+1) % mod
        correction = 180*(13*k-2)*(2*k+1) % mod
        all_words = (1000*scale*all_words - correction*inner) % mod
        inner = 27*(3*k-2)*(3*k-1)*inner % mod
        total = (scale*total + all_words) % mod
        den = scale*den % mod
    return 9*total*pow(10*den, -1, mod) % mod


if __name__ == "__main__":
    print(solve(10000))
