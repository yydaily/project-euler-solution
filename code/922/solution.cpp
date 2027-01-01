#include <iostream>
#include <vector>
constexpr long long mod = 1000000007;

long long half(long long x) {
    return (x + (x % 2) * mod) / 2;
}

long long solve(int m, int w) {
    int r = w - 3, size = 1;
    while (size <= r) size *= 2;
    long long ties = 0, both = 0;
    for (int mask = 0; mask < size; ++mask) {
        std::vector<int> poly(2*r + 1);
        for (int d = -r; d <= r; ++d) {
            for (int g = 0; g <= r - std::abs(d); ++g) {
                int count = (w - 1 - g - std::abs(d)) / 2;
                poly[d+r] += __builtin_parity(mask & g) ? -count : count;
            }
        }
        std::vector<long long> dp(1, 1);
        std::vector<long long> left;
        for (int t = 0; t < (m+1)/2; ++t) {
            if (t == m/2) left = dp;
            std::vector<long long> next(2*r*(t+1) + 1);
            for (int j = 0; j <= 2*r; ++j) {
                if (poly[j] == 0) continue;
                for (int i = 0; i <= 2*r*t; ++i) next[i+j] += dp[i] * poly[j];
            }
            for (int i = 0; i <= 2*r*(t+1); ++i) next[i] = (next[i] % mod + mod) % mod;
            dp.swap(next);
        }
        // Align the two symmetric powers at their centers.
        const auto& small = m%2 ? left : dp;
        long long center = 0;
        for (int i = 0; i < (int)small.size(); ++i)
            center = (center + small[i]*dp[i+(m%2)*r]) % mod;
        if (mask == 0) ties = center;
        both = (both + center) % mod;
    }
    // Average over all xor characters.
    for (int n = size; n > 1; n /= 2) both = half(both);
    long long count = w*(w-1)*(w-2)/6, total = 1;
    for (int i = 0; i < m; ++i) total = total * count % mod;
    return (half((total + ties) % mod) + mod - both) % mod;
}

int main() {
    std::cout << solve(8, 64) << '\n';
}
