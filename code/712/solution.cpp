#include <iostream>
#include <vector>
#include <cmath>
#include <algorithm>

long long solve(long long n) {
    const long long mod = 1000000007;
    int r = (int) std::sqrt(n);
    std::vector<long long> small(r + 1), large(r + 1);
    for (int i = 1; i <= r; ++i) {
        small[i] = i - 1;
        large[i] = n / i - 1;
    }
    long long total = 0;
    for (int p = 2; p <= r; ++p) {
        long long before = small[p - 1];
        if (small[p] == before) continue;
        for (long long q = n / p; q > 0; q /= p)
            total += q % mod * ((n - q) % mod) % mod;

        long long square = (long long) p * p;
        int end = (int) std::min<long long>(r, n / square);
        int split = std::min(end, r / p);
        for (int i = 1; i <= split; ++i)
            large[i] -= large[i * p] - before;
        for (int i = split + 1; i <= end; ++i)
            large[i] -= small[(int) (n / ((long long) i * p))] - before;
        for (int x = r; x >= square; --x)
            small[x] -= small[x / p] - before;
    }
    long long previous = small[r];
    for (int i = r; i >= 1; --i) {
        total += (large[i] - previous) % mod * i % mod * ((n - i) % mod) % mod;
        previous = large[i];
    }
    return 2 * total % mod;
}

int main() {
    std::cout << solve(1000000000000LL) << '\n';
}
