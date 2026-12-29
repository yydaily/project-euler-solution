#include <cstdint>
#include <iostream>
#include <vector>

using U64 = std::uint64_t;
constexpr int required[] = {1, 3, 7, 9, 13, 27};
constexpr int gaps[] = {5, 11, 15, 17, 19, 21, 23, 25};
constexpr int primes[] = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37,
                          41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97};

U64 multiplyMod(U64 a, U64 b, U64 mod) {
    return static_cast<__uint128_t>(a) * b % mod;
}

U64 powerMod(U64 base, U64 exponent, U64 mod) {
    U64 result = 1;
    while (exponent > 0) {
        if (exponent % 2)
            result = multiplyMod(result, base, mod);
        base = multiplyMod(base, base, mod);
        exponent /= 2;
    }
    return result;
}

bool isPrime(U64 n) {
    // All inputs are odd and >= 101. The first 12 prime bases cover 64 bits.
    U64 d = n - 1;
    int s = 0;
    while (d % 2 == 0) {
        d /= 2;
        ++s;
    }
    for (int i = 0; i < 12; ++i) {
        U64 x = powerMod(primes[i], d, n);
        if (x == 1 || x == n - 1)
            continue;
        for (int j = 1; j < s && x != n - 1; ++j)
            x = multiplyMod(x, x, n);
        if (x != n - 1)
            return false;
    }
    return true;
}

bool matches(U64 square) {
    for (int offset : required)
        if (!isPrime(square + offset))
            return false;
    for (int offset : gaps)
        if (isPrime(square + offset))
            return false;
    return true;
}

bool smallPrime(int p) {
    for (int d : primes) {
        if (d * d > p)
            break;
        if (p % d == 0)
            return false;
    }
    return true;
}

int main() {
    constexpr int size = 150000000 / 10;
    U64 total = 0;
    // For n = 10k, the tests modulo 3 and 7 leave four classes k = r + 21j.
    for (int r : {1, 8, 13, 20}) {
        int length = (size - 1 - r) / 21 + 1;
        std::vector<bool> blocked(length);
        for (int p = 11; p < 1000; p += 2) {
            if (!smallPrime(p))
                continue;
            bool forbidden[1000]{};
            for (int offset : required)
                forbidden[(p - offset % p) % p] = true;
            for (int j = 0; j < p; ++j) {
                int k = (r + 21 * j) % p;
                if (forbidden[100 * k * k % p])
                    for (int i = j; i < length; i += p)
                        blocked[i] = true;
            }
        }
        if (r == 1)
            blocked[0] = false; // A required prime for n = 10 can equal p.
        for (int j = 0; j < length; ++j) {
            if (blocked[j])
                continue;
            U64 n = 10 * (r + 21 * j);
            if (matches(n * n))
                total += n;
        }
    }
    std::cout << total << '\n';
}
