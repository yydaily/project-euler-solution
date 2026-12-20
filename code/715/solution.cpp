#include <iostream>
#include <vector>
#include <algorithm>
#include <cmath>

int chiSum(long long x) {
    return (int) (((x + 1) / 2) & 1);
}

long long solve(long long n) {
    const long long mod = 1000000007;
    int limit = (int) std::min<long long>(n, 20000000);
    std::vector<int> m(limit + 1);
    for (int j = 1; j <= limit; j += 2) m[j] = 1;
    for (int p = 3; p <= limit; p += 2) {
        if (m[p] != 1) continue;
        for (int j = p; j <= limit; j += 2 * p) m[j] *= -p;
        long long square = (long long) p * p;
        for (long long j = square; j <= limit; j += 2 * square) m[(int) j] = 0;
    }
    for (int j = 1; j <= limit; ++j) {
        int value = m[j] > 0 ? 1 : (m[j] < 0 ? -1 : 0);
        m[j] = m[j - 1] + (j % 4 == 1 ? value : -value);
    }

    // Store M(n/i) only for arguments above the sieve limit.
    int size = (int) (n / (limit + 1));
    std::vector<long long> large(size + 1);
    for (int i = size; i >= 1; --i) {
        long long x = n / i;
        int s = (int) std::sqrt(x);
        long long total = 1 + m[s] * chiSum(s);
        for (int j = 1; j <= s; j += 2) {
            long long q = x / j;
            if (j > 1) {
                long long v = q <= limit ? m[(int) q] : large[i * j];
                total += j % 4 == 3 ? v : -v;
            }
            total -= (m[j] - m[j - 1]) * chiSum(q);
        }
        large[i] = total;
    }

    int r = (int) std::sqrt(n);
    long long ans = 0;
    for (int i = 1; i <= r; ++i) {
        long long q = n / i;
        long long v = q <= limit ? m[(int) q] : large[i];
        long long t = (q % mod) * (q % mod + 1) / 2 % mod;
        ans += (m[i] - m[i - 1]) * (t * t % mod);
        ans += (v - m[r]) % mod * ((long long) i * i * i % mod) % mod;
    }
    return (ans % mod + mod) % mod;
}

int main() {
    std::cout << solve(1000000000000LL) << '\n';
}
