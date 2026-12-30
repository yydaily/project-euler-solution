#include <iostream>
#include <vector>
#include <algorithm>

int solve(int n) {
    const int mod = 1000000007, block = 256;
    int limit = n/4;
    std::vector<int> values(limit+1);
    std::vector<long long> buf(block);
    for (int lo = 0; lo <= limit; lo += block) {
        int hi = std::min(limit+1, lo+block);
        std::fill(buf.begin(), buf.end(), 0);
        // Large square shifts read only completed blocks.
        for (int k = 16; k*k < hi; ++k) {
            int shift = k*k, sign = k%2 == 0 ? -1 : 1;
            for (int j = std::max(0, shift-lo); j < hi-lo; ++j)
                buf[j] += sign*values[lo+j-shift];
        }
        for (int i = lo; i < hi; ++i) {
            long long acc = buf[i-lo];
            for (int k = 1; k < 16 && k*k <= i; ++k)
                acc += (k%2 == 0 ? -1 : 1)*values[i-k*k];
            long long value = (1+2*acc)%mod;
            if (value < 0) value += mod;
            values[i] = (int)value;
        }
    }

    // Each triangular number shifts the prefix series by its own degree.
    long long total = mod-1;
    for (int t = 0; t*(t+1)/2 <= n; ++t)
        total += values[(n-t*(t+1)/2)/4];
    return (int)(total%mod);
}

int main() {
    std::cout << solve(10000000) << '\n';
}
