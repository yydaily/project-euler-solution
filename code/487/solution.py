from math import isqrt


def evaluate(k, n, p):
    d = k+2
    x = n % p
    samples = [0]*(d+1)
    prefix = [1]*(d+1)
    invfact = [1]*(d+1)
    running, fact = 0, 1
    for i in range(1, d+1):
        running = (running+pow(i, k, p)) % p
        samples[i] = (samples[i-1]+running) % p
        prefix[i] = prefix[i-1]*(x-i+1) % p
        fact = fact*i % p
    invfact[d] = pow(fact, p-2, p)
    for i in range(d, 0, -1):
        invfact[i-1] = invfact[i]*i % p

    # The denominator at node i is (-1)^(d-i) i! (d-i)!.
    suffix, result = 1, 0
    for i in range(d, -1, -1):
        term = samples[i]*prefix[i]*suffix*invfact[i]*invfact[d-i] % p
        result += -term if (d-i) % 2 else term
        suffix = suffix*(x-i) % p
    return result % p


if __name__ == "__main__":
    print(sum(evaluate(10000, 10**12, p)
              for p in range(2000000001, 2000002000, 2)
              if all(p % j for j in range(3, isqrt(p)+1, 2))))
