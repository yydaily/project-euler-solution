#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 999676999;

Int solve(int n) {
    std::vector<int> spf(n+1);
    for (int p = 2; p*p <= n; ++p)
        if (!spf[p])
            for (int j = p*p; j <= n; j += p)
                if (!spf[j]) spf[j] = p;

    std::vector<Int> d(n+1), dp(n+1);
    dp[0] = 1;
    for (int k = 1; k <= n; ++k) {
        int p = spf[k];
        d[k] = p == 0 ? 1 : k/p + p*d[k/p];
        // Increasing order permits repeated parts.
        for (int j = k; j <= n; ++j)
            dp[j] = (dp[j] + d[k]*dp[j-k])%mod;
    }
    Int total = 0;
    for (int j = 1; j <= n; ++j) total += dp[j];
    return total%mod;
}

int main() {
    std::cout << solve(50000) << '\n';
}
