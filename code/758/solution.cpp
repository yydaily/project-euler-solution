#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long power2(long long e) {
    long long x = 2, y = 1;
    for (; e > 0; e /= 2) {
        if (e % 2 == 1) y = y*x % MOD;
        x = x*x % MOD;
    }
    return y;
}

long long quotient(long long u, long long v) {
    long long base = power2(v), block = 1, total = 0;
    for (long long q = u/v; q > 0; q /= 2) {
        if (q % 2 == 1) total = (total*base + block) % MOD;
        block = block * (1 + base) % MOD;
        base = base*base % MOD;
    }
    return power2(u%v) * total % MOD;
}

// Capacities 2^u - 1 and 2^v - 1, u > v, gcd(u, v) = 1.
long long pours(long long u, long long v) {
    long long a = 1, b = 1;
    while (v > 1) {
        long long c = (a + quotient(u, v)*b) % MOD;
        long long r = u % v;
        a = b;
        b = c;
        u = v;
        v = r;
    }
    return (2*b + MOD - 2) % MOD;
}

long long solve(int limit) {
    std::vector<bool> composite(limit);
    std::vector<long long> powers;
    long long total = 0;
    for (int p = 2; p < limit; ++p) {
        if (composite[p]) continue;
        for (int j = p*p; j < limit; j += p) composite[j] = true;
        long long u = (long long)p*p*p*p*p;
        for (long long v : powers) total += pours(u, v);
        powers.push_back(u);
    }
    return total % MOD;
}

int main() {
    std::cout << solve(1000) << '\n';
}
