#include <iostream>
#include <cmath>
#include <vector>

constexpr long long MOD = 993353399;

long long solve(long long lo, long long hi) {
    int size = (int)(hi-lo+1), limit = (int)std::sqrt(hi);
    std::vector<char> composite(limit+1), skip(size);
    std::vector<long long> rest(size), f(size, 1);
    for (int i = 0; i < size; ++i) rest[i] = lo+i-1;
    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        if (p <= limit/p) {
            for (int j = p*p; j <= limit; j += p) composite[j] = true;
        }
        int offset = (int)((p-lo%p)%p);
        for (int i = offset; i < size; i += p) {
            if (lo+i > p) skip[i] = true;
        }
        for (int i = (offset+1)%p; i < size; i += p) {
            if (skip[i] || rest[i] == 0) continue;
            long long phi = p-1, term = 1;
            while (rest[i]%p == 0) {
                rest[i] /= p;
                term = (term*p%MOD*p+phi)%MOD;
                phi = phi*p%MOD;
            }
            f[i] = f[i]*term%MOD;
        }
    }
    long long total = 0;
    for (int i = 0; i < size; ++i) {
        if (skip[i] || lo+i < 2) continue;
        long long m = (lo+i-1)%MOD;
        if (rest[i] > 1) {
            long long q = rest[i]%MOD;
            f[i] = f[i]*((q*q+q-1+MOD)%MOD)%MOD;
        }
        total = (total + m*(m+f[i]))%MOD;
    }
    return total;
}

int main() {
    std::cout << solve(10000000000000000, 10000000001000000) << '\n';
}
