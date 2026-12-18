def solve(primes):
    roots = [0]
    modulus = 1
    for p in primes:
        roots_mod_p = [r for r in range(1, p) if r**3 % p == 1]
        inverse = pow(modulus, -1, p)
        roots = [x + modulus * ((r - x) * inverse % p)
                 for x in roots for r in roots_mod_p]
        modulus *= p
    return sum(roots) - 1


if __name__ == "__main__":
    print(solve([2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43]))
