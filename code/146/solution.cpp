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

int main() {
    // n = 10k. Sieve k by the forbidden residues of each required offset.
    constexpr int size = 150000000 / 10;
    std::vector<bool> blocked(size);
    for (int p : primes) {
        for (int r = 0; r < p; ++r) {
            for (int offset : required) {
                if ((100 * r * r + offset) % p != 0)
                    continue;
                for (int k = r; k < size; k += p)
                    blocked[k] = true;
                break;
            }
        }
    }

    U64 total = 0;
    for (int k = 1; k < size; ++k) {
        U64 n = 10 * k;
        if (!blocked[k] && matches(n * n))
            total += n;
    }
    std::cout << total << '\n';
}
