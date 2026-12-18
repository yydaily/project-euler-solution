#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>

long long power(long long a, int e, int p) {
    long long result = 1;
    while (e) {
        if (e & 1) result = result * a % p;
        a = a * a % p;
        e >>= 1;
    }
    return result;
}

// Find r with 2*r*r = 1 (mod p).
int root(int p) {
    if (p % 8 == 7) return power(2, (p - 3) / 4, p);

    // Tonelli-Shanks variant maintaining t = 2*r*r (mod p).
    int q = p - 1, s = 0;
    while (q % 2 == 0) {
        q /= 2;
        ++s;
    }
    int z = 3;
    while (power(z, (p - 1) / 2, p) == 1) ++z;
    long long c = power(z, q, p);
    long long r = power(2, (q - 1) / 2, p);
    long long t = 2 * r * r % p;
    while (t != 1) {
        int i = 0;
        for (long long u = t; u != 1; u = u * u % p) ++i;
        long long b = power(c, 1 << (s - i - 1), p);
        r = r * b % p;
        c = b * b % p;
        t = t * c % p;
        s = i;
    }
    return r;
}

int main() {
    constexpr int limit = 50'000'000;
    int bound = std::sqrt(2LL * limit * limit - 1);
    std::vector<bool> sieve(bound + 1), composite(limit + 1);
    for (int p = 3; p * p <= bound; p += 2) {
        if (sieve[p]) continue;
        for (int j = p * p; j <= bound; j += 2 * p) sieve[j] = true;
    }
    for (int p = 7; p <= bound; p += 2) {
        if (sieve[p] || (p % 8 != 1 && p % 8 != 7)) continue;
        int r = root(p);
        for (int start : {r, p - r}) {
            if (2LL * start * start - 1 == p) start += p;  // Keep the prime itself.
            for (int n = start; n <= limit; n += p) composite[n] = true;
        }
    }
    std::cout << std::count(composite.begin() + 2, composite.end(), false) << '\n';
}
