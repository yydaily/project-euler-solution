#include <iostream>
#include <vector>
#include <iomanip>

const long long MOD = 1000000000;

std::vector<long long> multiply(const std::vector<long long>& a, const std::vector<long long>& b) {
    int k = a.size();
    std::vector<long long> raw(2*k);
    // In each batch, a cell receives at most eight products.
    for (int i = 0; i < k; i++) {
        if (a[i] != 0)
            for (int j = 0; j < k; j++) raw[i+j] += a[i]*b[j];
        if (i%8 == 7 || i == k-1)
            for (int j = 0; j < 2*k; j++) raw[j] %= MOD;
    }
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
