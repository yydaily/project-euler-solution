#include <iostream>

constexpr long long MOD = 1000000007;

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}

long long power(long long a, long long e, long long mod) {
    long long r = 1;
    for (; e > 0; e /= 2) {
        if (e%2 == 1) r = r*a%mod;
        a = a*a%mod;
    }
    return r;
}

long long order(long long m) {
    long long rest = m, period = m;
    for (long long p = 2; rest > 1; ++p) {
        if (p*p > rest) p = rest;
        if (rest%p != 0) continue;
        period -= period/p;
        while (rest%p == 0) rest /= p;
    }
    rest = period;
    for (long long p = 2; rest > 1; ++p) {
        if (p*p > rest) p = rest;
        if (rest%p != 0) continue;
        while (rest%p == 0) rest /= p;
        while (period%p == 0 && power(10, period/p, m) == 1) period /= p;
    }
    return period;
}

long long smallest(long long a, long long b) {
    long long den = 10*b-a;
    if (den <= 0) return 0;
    long long minLen = 1;
    for (long long scale = 1; a*scale < b; scale *= 10) ++minLen;
    long long best = MOD, digit = 0;
    for (long long d = 1; d <= 9; ++d) {
        if (den%d != 0) continue;
        long long m = den/d;
        if (gcd(m, 10) != 1) continue;
        long long step = order(m);
        long long len = (minLen+step-1)/step*step;
        if (len >= best) continue;
        // Above 10^8 the upper digit test only needs the sign.
        long long scale = 1;
        for (long long j = 1; j < len && j <= 8; ++j) scale *= 10;
        if (((d+1)*a-10*b)*scale >= d*b) continue;
        best = len;
        digit = d;
    }
    if (digit == 0) return 0;
    return digit*b*(power(10,best,MOD)-1)%MOD*power(den,MOD-2,MOD)%MOD;
}

long long solve(int limit) {
    long long total = 0;
    for (int u = 1; u <= limit; ++u) {
        for (int v = 1; v <= limit; ++v) {
            if (gcd(u,v) == 1) total += smallest(u*u*u,v*v*v);
        }
    }
    return total%MOD;
}

int main() {
    std::cout << solve(200) << '\n';
}
