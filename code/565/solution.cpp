#include <iostream>
#include <vector>
#include <cmath>

long long multiples(long long n, long long step) {
    long long t = n/step;
    return step*(t*(t+1)/2);
}

long long exact(long long n, long long t, long long p) {
    long long value = multiples(n,t);
    if (t <= n/p) value -= multiples(n,t*p);
    return value;
}

long long inverse(long long p) {
    long long u = 4034, v = p, x = 1, y = 0;
    while (v != 0) {
        long long next = x-u/v*y, rem = u%v;
        x = y;
        y = next;
        u = v;
        v = rem;
    }
    return (x+p)%p;
}

long long solve(long long n) {
    int root = (int)std::sqrt(n), size = (int)((n+1)/4034);
    std::vector<bool> composite(root+1), bad(size+1);
    std::vector<long long> powers, bases;
    long long total = 0;
    for (long long p = 2; p <= root; ++p) {
        if (composite[(int)p]) continue;
        for (long long i = p*p; i <= root; i += p) composite[(int)i] = true;
        // Sieve 4034*j-1 from p^2 onward so p itself survives.
        if (4034%p != 0) {
            long long j = (p*p+4034)/4034;
            j += (inverse(p)-j%p+p)%p;
            for (; j <= size; j += p) bad[(int)j] = true;
        }
        long long t = p, sigma = p+1;
        while (t <= n/p) {
            t *= p;
            sigma = (sigma+t)%2017;
            if (sigma != 0) continue;
            total += exact(n,t,p);
            if (t <= n/12101) {
                powers.push_back(t);
                bases.push_back(p);
            }
        }
    }
    for (int j = 1; j <= size; ++j) {
        if (bad[j]) continue;
        long long p = 4034L*j-1;
        total += exact(n,p,p);
        if (p <= n/12101) {
            powers.push_back(p);
            bases.push_back(p);
        }
    }
    // 12101^3 exceeds n, so intersections of two powers suffice.
    for (int i = 0; i < (int)powers.size(); ++i) {
        long long t = powers[i], p = bases[i];
        for (int j = 0; j < i; ++j) {
            long long u = powers[j], q = bases[j];
            if (p == q || t*u > n) continue;
            total -= exact(n,t*u,p);
            if (t*u <= n/q) total += exact(n,t*u*q,p);
        }
    }
    return total;
}

int main() {
    std::cout << solve(100000000000LL) << '\n';
}
