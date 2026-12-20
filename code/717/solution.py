def solve(limit):
    composite = bytearray(limit)
    total = 0
    for p in range(3, limit, 2):
        if composite[p]:
            continue
        if p * p < limit:
            composite[p*p::2*p] = b"\x01" * ((limit - 1 - p*p) // (2*p) + 1)
        a = pow(2, pow(2, p, p - 1), p)
        quotient = pow(2, p - 1, p * p) // p
        total += (a * quotient + (a & 1)) % p
    return total


if __name__ == "__main__":
    print(solve(10**7))
