#include <iostream>
#include <algorithm>
#include <cmath>
#include <vector>

constexpr long long MOD = 993353399;

long long solve(long long lo, long long hi) {
    int size = (int)(hi-lo+1), limit = (int)std::sqrt(hi);
    std::vector<char> skip(size);
    std::vector<long long> rest(size), f(size, 1);
    for (int i = 0; i < size; ++i) rest[i] = lo+i-1;
    int root = (int)std::sqrt(limit);
    int block = std::max(32768, root);
    std::vector<char> base(root+1), composite(block);
    for (int p = 2; p*p <= root; ++p)
        if (!base[p])
            for (int j = p*p; j <= root; j += p) base[j] = true;
    for (int left = 2; left <= limit; left += block) {
        int right = std::min(limit, left+block-1);
        std::fill(composite.begin(), composite.end(), false);
        for (int q = 2; q*q <= right; ++q) {
            if (base[q]) continue;
            int first = std::max(q*q, (left+q-1)/q*q);
            for (int j = first; j <= right; j += q) composite[j-left] = true;
        }
        for (int p = left; p <= right; ++p) {
            if (composite[p-left]) continue;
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
