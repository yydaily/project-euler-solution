#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 1000000007;

Int independent(int first, int peak, int last) {
    if (first < 1 || last > peak) return 1;
    int width = first;
    std::vector<Int> dp(1 << width);
    for (int m = 0; m < (1 << width); ++m)
        if ((m & (m << 1)) == 0) dp[m] = 1;
    // Mirror the two halves around their common middle row.
    int steps = first == last ? peak-first : 2*peak-first-last;
    for (int step = 1; step <= steps; ++step) {
        // Sum dp over every subset of each available mask.
        for (int bit = 1; bit < (1 << width); bit *= 2)
            for (int m = 0; m < (1 << width); ++m)
                if ((m & bit) != 0) dp[m] += dp[m^bit];
        int next = width+(step <= peak-first ? 1 : -1);
        std::vector<Int> row(1 << next);
        for (int m = 0; m < (1 << next); ++m) {
            if ((m & (m << 1)) != 0) continue;
            int blocked = m | (next > width ? m >> 1 : m << 1);
            row[m] = dp[(~blocked) & ((1 << width)-1)]%mod;
        }
        dp.swap(row);
        width = next;
    }
    Int sum = 0;
    for (Int v : dp) sum += first == last ? v*v%mod : v;
    return sum%mod;
}

Int memo[11][11];

Int peel(int u, int v) {
    if (memo[u][v] != 0) return memo[u][v];
    if (v == 0) return memo[u][v] = independent(u,2*u-1,u);
    Int total = u == 1 && v == 1 ? 1 : 0;
    for (int w = 0; w < u; ++w) {
        Int corner = independent(u-2,u-2,w);
        Int term = peel(v,w);
        for (int i = 0; i < 6; ++i) term = term*corner%mod;
        total += term;
    }
    return memo[u][v] = total%mod;
}

Int solve(int n) {
    return (2*peel(n,n)-(n == 1 ? 1 : 0)+mod)%mod;
}

int main() {
    std::cout << solve(10) << '\n';
}
