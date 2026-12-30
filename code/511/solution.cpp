#include <iostream>
#include <vector>
#include <iomanip>

const long long MOD = 1000000000;

using Coeffs = std::vector<long long>;

Coeffs product(const long long* a, const long long* b, int k) {
    Coeffs raw(2*k);
    if (k <= 96) {
        // In each batch, a cell receives at most eight products.
        for (int i = 0; i < k; i++) {
            if (a[i] != 0)
                for (int j = 0; j < k; j++) raw[i+j] += a[i]*b[j];
            if (i%8 == 7 || i == k-1)
                for (auto& v : raw) v %= MOD;
        }
        return raw;
    }

    int m = (k+1)/2;
    Coeffs x(m), y(m);
    for (int i = 0; i < m; i++) {
        x[i] = (a[i]+(i+m < k ? a[i+m] : 0))%MOD;
        y[i] = (b[i]+(i+m < k ? b[i+m] : 0))%MOD;
    }
    auto lo = product(a, b, m);
    auto hi = product(a+m, b+m, k-m);
    auto mid = product(x.data(), y.data(), m);
    for (int i = 0; i < 2*m; i++) raw[i] = lo[i];
    for (int i = 0; i < 2*(k-m); i++) raw[i+2*m] = hi[i];
    for (int i = 0; i < 2*m; i++) {
        long long cross = mid[i]-lo[i]-(i < 2*(k-m) ? hi[i] : 0);
        raw[i+m] = (raw[i+m]+cross+2*MOD)%MOD;
    }
    return raw;
}

Coeffs multiply(const Coeffs& a, const Coeffs& b) {
    int k = a.size();
    auto raw = product(a.data(), b.data(), k);
    std::vector<long long> result(k);
    for (int i = 0; i < k; i++) result[i] = (raw[i]+raw[i+k])%MOD;
    return result;
}

long long solve(long long n, int k) {
    std::vector<long long> base(k), result(k);
    for (long long d = 1; d*d <= n; d++) {
        if (n%d != 0) continue;
        base[(int)(d%k)]++;
        if (d*d != n) base[(int)(n/d%k)]++;
    }
    result[0] = 1;
    for (long long e = n; e > 0; e >>= 1) {
        if ((e&1) != 0) result = multiply(result,base);
        if (e > 1) base = multiply(base,base);
    }
    return result[(int)((k-n%k)%k)];
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve(1234567898765LL,4321) << '\n';
}
