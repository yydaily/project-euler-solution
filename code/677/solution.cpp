#include <iostream>
#include <vector>

const long long MOD = 1000000007;
using Series = std::vector<long long>;
long long conv(const Series &a, const Series &b, int n, int step) {
    long long result = 0;
    for (int i = 1; i <= n/step; ++i)
        result = (result + a[i]*b[n-i*step]) % MOD;
    return result;
}

long long pairCount(const Series &f, int n) {
    long long result = 0;
    for (int i = 1; 2*i < n; ++i)
        result = (result + f[i]*f[n-i]) % MOD;
    if (n%2 == 0) {
        long long half = f[n/2];
        result = (result + half*(half+1)/2) % MOD;
    }
    return result;
}

long long tripleCount(const Series &f, const Series &pairs, int n) {
    long long three = conv(f, pairs, n, 1) + conv(f, f, n, 2);
    if (n%3 == 0) three += f[n/3];
    return three * 333333336 % MOD;
}

long long extend(const Series &f, Series &pairs, int n) {
    pairs[n] = pairCount(f, n);
    return tripleCount(f, pairs, n);
}

long long solve(int n) {
    Series a(n+1), c(n+1), y(n+1);
    Series a2(n+1), c2(n+1), a3(n+1);
    for (int m = 0; m < n; ++m) {
        int empty = m == 0 ? 1 : 0;
        a3[m] = extend(a, a2, m);
        c2[m] = pairCount(c, m);
        c[m+1] = (2*(empty+a[m]+a2[m])+a3[m]) % MOD;
        y[m+1] = (empty+c[m]+c2[m]) % MOD;
        a[m+1] = (c[m+1]+y[m+1]) % MOD;
    }
    int m = n-1;
    long long c3 = tripleCount(c, c2, m);
    long long a4 = conv(a, a3, m, 1) + conv(a, a2, m, 2) + conv(a, a, m, 3);
    if (m%4 == 0) a4 += a[m/4];
    long long vertices = a[n]+a4*250000002 % MOD+a3[m]+c3;
    long long directed = conv(a, a, n, 1) - conv(y, y, n, 1);
    long long fixed = n%2 == 0 ? c[n/2] : 0;
    return ((vertices-(directed-fixed)*500000004) % MOD + MOD) % MOD;
}

int main() {
    std::cout << solve(10000) << '\n';
}
