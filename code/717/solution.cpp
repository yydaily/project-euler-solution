#include <iostream>
#include <vector>

long long power(long long exponent, long long mod) {
    long long x = 2, result = 1;
    for (; exponent > 0; exponent >>= 1) {
        if ((exponent & 1) != 0) result = result * x % mod;
        x = x * x % mod;
    }
    return result;
}

// Two base-p digits of 2^(p-1) modulo p^2.
long long quotient(long long p) {
    long long lo = 1, hi = 0, bit = 1;
    while (bit <= (p - 1) / 2) bit *= 2;
    for (; bit > 0; bit >>= 1) {
        long long factor = ((p - 1) & bit) == 0 ? 1 : 2;
        long long product = factor * lo * lo;
        hi = (2 * factor * lo * hi + product / p) % p;
        lo = product % p;
    }
    return hi;
}

long long solve(int limit) {
    std::vector<bool> composite(limit);
    long long total = 0;
    for (int p = 3; p < limit; p += 2) {
        if (composite[p]) continue;
        if ((long long) p * p < limit)
            for (int j = p * p; j < limit; j += 2 * p) composite[j] = true;
        long long a = power(power(p, p - 1), p);
        total += (a * quotient(p) + (a & 1)) % p;
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
