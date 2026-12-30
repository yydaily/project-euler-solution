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

long long geometric(long long base, long long q) {
    long long block = 1, total = 0;
    for (; q > 0; q /= 2) {
        if (q % 2 == 1) total = (total*base + block) % MOD;
        block = block * (1 + base) % MOD;
        base = base*base % MOD;
    }
    return total;
}

long long quotient(long long u, long long v) {
    return power2(u%v) * geometric(power2(v), u/v) % MOD;
}

// Powers 2^u, 2^v and the coefficients of the final count.
struct State {
    long long x, y, a, b;
};

State lift(long long u, long long v) {
    if (v == 1) return {power2(u), 2, 0, 1};
    State s = lift(v, u%v);
    long long q = s.y * geometric(s.x, u/v) % MOD;
    return {(q*(s.x-1)+s.y) % MOD, s.x, s.b, (s.a+q*s.b) % MOD};
}

long long pours(long long u, long long v) {
    State s = lift(u, v);
    return (2*(s.a+s.b) + MOD - 2) % MOD;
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
