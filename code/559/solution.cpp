#include <iostream>
#include <vector>

const long long MOD = 1000000123;

long long power(long long x, long long e) {
    long long value = 1;
    for (; e > 0; e >>= 1) {
        if ((e&1) != 0) value = value*x%MOD;
        x = x*x%MOD;
    }
    return value;
}

long long solve(int n, int rows, int first, int last) {
    std::vector<long long> f(n+1), d(n/2+1);
    f[0] = d[0] = 1;
    for (int i = 1; i <= n; i++) f[i] = f[i-1]*i%MOD;
    long long factor = power(f[n], rows), inv = power(f[n], MOD-2);
    for (int i = n; i > 0; i--) {
        f[i] = power(inv, rows);
        inv = inv*i%MOD;
    }

    long long total = 0;
    for (int k = first; k <= last; k++) {
        int m = (n-1)/k;
        bool full = n%k == 0;
        int end = full ? (m+1)/2 : m;
        // Reciprocal series with coefficients f[k*i].
        for (int j = 1; j <= end; j++) {
            long long v = 0;
            for (int i = 1; i <= j; i++) {
                v += d[j-i]*f[k*i];
                if (i%8 == 0) v %= MOD;
            }
            d[j] = (MOD-v%MOD)%MOD;
        }
        long long value = 0;
        if (full) {
            // For k dividing n we only need [z^(m+1)] F(z) D_half(z)^2.
            for (int i = 0; i <= end; ++i) {
                long long v = 0;
                for (int j = 0; j < i; ++j) {
                    v += d[j]*f[n-(i+j)*k];
                    if (j%8 == 7) v %= MOD;
                }
                v = (2*(v%MOD)+d[i]*f[n-2*i*k])%MOD;
                value = (value+d[i]*v)%MOD;
            }
        } else {
            for (int i = 0; i <= m; i++) value = (value+d[i]*f[n-i*k])%MOD;
        }
        total += m%2 == 0 ? value : -value;
    }
    return (total%MOD+MOD)%MOD*factor%MOD;
}

int main() {
    std::cout << solve(50000, 50000, 1, 50000) << '\n';
}
