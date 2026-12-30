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
    int odd = (limit+1)/2;
    std::vector<int> m(odd+1, 1);
    m[0] = 0;
    for (int p = 3; p*p <= limit; p += 2) {
        if (m[(p+1)/2] != 1) continue;
        for (int k = (p+1)/2; k <= odd; k += p) m[k] *= -p;
        for (int k = (p*p+1)/2; k <= odd; k += p*p) m[k] = 0;
    }
    for (int k = 1; k <= odd; ++k) {
        int value = m[k] > 0 ? 1 : (m[k] < 0 ? -1 : 0);
        // Any missing prime exceeds sqrt(limit) and occurs only once.
        if (std::abs(m[k]) != 2*k-1) value = -value;
        m[k] = m[k-1] + (k%2 == 1 ? value : -value);
    }

    // Store M(n/i) only for arguments above the sieve limit.
    int size = (int) (n / (limit + 1));
    std::vector<long long> large(size + 1);
    for (int i = size; i >= 1; --i) {
        long long x = n / i;
        int s = (int) std::sqrt(x);
        int count = (s+1)/2;
        long long total = 1 + m[count] * chiSum(s);
        for (int k = 1; k <= count; ++k) {
            int j = 2*k-1;
            long long q = x / j;
            if (k > 1) {
                long long v = q <= limit ? m[(int)(q+1)/2] : large[i*j];
                total += k%2 == 1 ? -v : v;
            }
            total -= (m[k]-m[k-1]) * chiSum(q);
        }
        large[i] = total;
    }

    int r = (int) std::sqrt(n);
    long long ans = 0;
    for (int i = 1; i <= r; ++i) {
        long long q = n / i;
        long long v = q <= limit ? m[(int)(q+1)/2] : large[i];
        long long t = (q % mod) * (q % mod + 1) / 2 % mod;
        ans += (m[(i+1)/2] - m[i/2]) * (t * t % mod);
        ans += (v - m[(r+1)/2]) % mod * ((long long) i * i * i % mod) % mod;
    }
    return (ans % mod + mod) % mod;
}

int main() {
    std::cout << solve(1000000000000LL) << '\n';
}
