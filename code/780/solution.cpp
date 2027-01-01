#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

const long long MOD = 1000000007;
const long long P = 708158977, Q = 408855776;

long long divisorSum(long long n) {
    long long sum = 0, i = 1;
    for (; i*i <= n; ++i) sum += n/i;
    return 2*sum - (i-1)*(i-1);
}

// Sum floor(P*c*i/Q) over 1 <= i <= n.
long long floors(long long n, long long c) {
    ++n;
    long long a = P*c, b = 0, m = Q, total = 0;
    while (true) {
        total += n*(n-1)/2*(a/m) + n*(b/m);
        a %= m;
        b %= m;
        long long y = a*n + b;
        if (y < m) return total;
        n = y/m;
        b = y%m;
        long long tmp = a;
        a = m;
        m = tmp;
    }
}

long long strips(long long m) {
    long long limit = m*Q/P;
    int r = (int)std::sqrt((double)limit);
    std::vector<int> mu(r+2);
    mu[1] = 1;
    for (int i = 1; i <= r; ++i)
        for (int j = 2*i; j <= r; j += i) mu[j] -= mu[i];
    long long total = 0;
    for (int h = 1; h <= r; ++h) {
        if (mu[h] == 0) continue;
        for (long long g = 1; g <= r/h; ++g) {
            long long t = limit/(g*g*h*h);
            for (long long a = 1; a*a <= t; ++a) {
                long long c = g*h*h*a, last = t/a;
                long long count = 2*(last-a)+1;
                long long weight = 2*(floors(last,c)-floors(a-1,c)) - P*c*a/Q;
                total += mu[h]*(count*(m/g)-weight);
            }
        }
    }
    return total;
}

long long correction(long long x) {
    int small = (int)std::sqrt((double)x);
    std::vector<long long> cache(small+1);
    for (int i = 1; i <= small; ++i) cache[i] = divisorSum(i);
    std::vector<int> blocked(small+1);
    long long total = divisorSum(x);
    for (int v = 1; 3LL*v*v < x; ++v) {
        // Mark all numbers sharing a prime with this row, using v as the stamp.
        int w = v;
        for (int d = 2; w > 1; ++d) {
            if (d*d > w) d = w;
            if (w%d != 0) continue;
            for (int j = v+d; j <= small; j += d) blocked[j] = v;
            while (w%d == 0) w /= d;
        }
        for (long long u = v+1; u*u+u*v+v*v <= x; ++u) {
            if ((u-v)%3 == 0 || blocked[(int)u] == v) continue;
            long long k = x/(u*u+u*v+v*v);
            total += 2*(k <= small ? cache[(int)k] : divisorSum(k));
        }
    }
    return total;
}

long long solve(long long n) {
    long long m = n/2;
    long long result = 2*divisorSum(m) + 4*(strips(m)%MOD - correction(n/4));
    return (result%MOD + MOD)%MOD;
}

int main() {
    std::cout << solve(1000000000) << '\n';
}
