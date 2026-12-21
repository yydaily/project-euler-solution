def residue(n, p):
    mod = p**3
    count = min(3*p, n+1)
    diff = [pow(i, n, mod) for i in range(count)]
    # Keep the p-free part even when the coefficient vanishes modulo p^3.
    unit, exponent, total = 1, 0, 0
    for j in range(count):
        choose = unit*pow(p, exponent, mod) % mod
        total = (total + choose*diff[0]*pow(2, n-j, mod)) % mod
        if j+1 == count:
            break
        for i in range(count-j-1):
            diff[i] = (diff[i+1]-diff[i]) % mod
        a, b = n-j, j+1
        while a % p == 0:
            a //= p
            exponent += 1
        while b % p == 0:
            b //= p
            exponent -= 1
        unit = unit*a*pow(b, -1, mod) % mod
    return total


def solve(n):
    answer, product = 0, 1
    for p in (83, 89, 97):
        mod = p**3
        step = (residue(n, p)-answer)*pow(product, -1, mod) % mod
        answer += product*step
        product *= mod
    return answer


if __name__ == "__main__":
    print(solve(10**18))
