#include <iostream>
#include <vector>
#include <cmath>

const long long MOD = 1000000007;

long long inverse(long long base) {
    long long result = 1;
    for (long long e = MOD-2; e > 0; e >>= 1) {
        if ((e & 1) != 0) result = result*base%MOD;
        base = base*base%MOD;
    }
    return result;
}

long long solve(int m, long long n) {
    int root = (int)std::sqrt(n);
    std::vector<long long> low(root+1), high(root+1);
    for (int i = 1; i <= root; ++i) {
        low[i] = i;
        high[i] = n/i%MOD;
    }
    long long scale = 1;
    for (int p = 2; p <= m; ++p) {
        int d = 2;
        while (d*d <= p && p%d != 0) ++d;
        if (d*d <= p) continue;
        int e = 0;
        for (int x = m/p; x > 0; x /= p) e += x;
        scale = scale*((e+1)*(e+2)/2)%MOD;
        long long weight = e*inverse(e+2)%MOD;

        // Update prefix sums at floor quotients in descending order.
        for (int i = 1; i <= root; ++i) {
            int j = i*p;
            long long v = j <= root ? high[j] : low[(int)(n/j)];
            high[i] = (high[i] + MOD - weight*v%MOD)%MOD;
        }
        for (int x = root; x >= p; --x)
            low[x] = (low[x] + MOD - weight*low[x/p]%MOD)%MOD;
    }

    long long total = 0;
    for (int i = 1; i <= root; ++i) {
        long long extra = (low[i]-low[i-1])*((n/i-root)%MOD);
        total = (total + high[i] + extra)%MOD;
    }
    return (total+MOD)*scale%MOD;
}

int main() {
    std::cout << solve(200, 1000000000000LL) << '\n';
}
