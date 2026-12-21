from math import gcd


def solve():
    n = 36
    support = [[sum(1 << j for j in range(-r % d, n, d))
                for r in range(d)] for d in range(1, n + 1)]
    groups = [[sum(1 << j for j in range(n) if gcd(r+j, n) == gcd(d, n))
               for d in range(1, n+1)] for r in range(n)]

    def match(i, used):
        if i == len(masks):
            return True
        avail = masks[i] & ~used
        while avail:
            bit = avail & -avail
            if match(i + 1, used | bit):
                return True
            avail -= bit
        return False

    starts = list(range(1, n+1))
    modulus = n
    for factor in (8, 3, 5, 7, 11, 13, 17, 5, 19, 23, 29, 31):
        divisors = [d for d in range(n, 0, -1)
                    if modulus*factor % d == 0 and n % d != 0]
        accepted = []
        for base in starts:
            group = groups[base % n]
            for a in range(base, modulus*factor+1, modulus):
                masks = []
                for d in divisors:
                    options = support[d-1][a % d] & group[d-1]
                    if options == 0:
                        break
                    masks.append(options)
                else:
                    if match(0, 0):
                        accepted.append(a)
        starts = accepted
        modulus *= factor
    return sorted(starts)[35]


if __name__ == "__main__":
    print(solve())
