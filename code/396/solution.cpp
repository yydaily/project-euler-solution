#include <iostream>

constexpr long long MOD = 1000000000;

long long advance(long long t, bool large) {
    // For exponents >= 9, adding MOD preserves both prime-power residues.
    long long exponent = large ? t + MOD : t;
    long long factor = 2;
    while (exponent > 0) {
        if ((exponent & 1) != 0) t = t * factor % MOD;
        factor = factor * factor % MOD;
        exponent >>= 1;
    }
    return t;
}

long long length(int n) {
    long long t = 3 + (n & 1);
    if ((n & 2) != 0) t *= 2;
    if ((n & 4) != 0) t = advance(t, false);
    if ((n & 8) != 0) {
        long long rounds = t;
        for (int i = 0; i < rounds; ++i) {
            long long next = advance(t, i > 0);
            if (i > 0 && next == t) break;
            t = next;
        }
    }
    return (t + MOD - 3) % MOD;
}

int main() {
    long long total = 0;
    for (int n = 1; n < 16; ++n) total += length(n);
    std::cout << total % MOD << '\n';
}
