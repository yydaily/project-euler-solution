#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>
const long long mod = 1000000007;

long long power(long long x, int e) {
    long long result = 1;
    while (e > 0) {
        if (e % 2 == 1) result = result*x % mod;
        x = x*x % mod;
        e /= 2;
    }
    return result;
}

long long solve(int n) {
    if (n < 2) return 0;
    int r = (int)std::sqrt(n);
    std::vector<int> small(r+1), large(r+1), exps, counts;
    for (int i = 1; i <= r; ++i) {
        small[i] = i-1;
        large[i] = n/i-1;
    }
    for (int p = 2; p <= r; ++p) {
        if (small[p] == small[p-1]) continue;
        int prev = small[p-1], end = std::min(r, n/(p*p));
        for (int i = 1; i <= end; ++i) {
            int q = i*p;
            large[i] -= (q <= r ? large[q] : small[n/q]) - prev;
        }
        for (int i = r; i >= p*p; --i) small[i] -= small[i/p]-prev;
        int e = 0;
        for (int x = n/p; x > 0; x /= p) e += x;
        if (exps.empty() || exps.back() != e) {
            exps.push_back(e);
            counts.push_back(0);
        }
        ++counts.back();
    }

    // For p > r, the exponent in n! is exactly floor(n/p).
    int last = small[r];
    for (int e = r; e >= 1; --e) {
        if (large[e] == last) continue;
        exps.push_back(e);
        counts.push_back(large[e]-last);
        last = large[e];
    }

    long long total = 0;
    for (int start = 1; start <= exps[0]; ) {
        int end = exps[0];
        long long ways = 1;
        for (int i = 0; i < int(exps.size()) && exps[i] >= start; ++i) {
            int q = exps[i] / start;
            end = std::min(end, exps[i] / q);
            ways = ways * power(q+1, counts[i]) % mod;
        }
        total = (total + (end-start+1)*(ways-1)) % mod;
        start = end + 1;
    }
    return (total + mod) % mod;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
