#include <iostream>
#include <vector>
#include <algorithm>

const int MOD = 1000000007;

int wins(int n, int k, int width) {
    std::vector<int> g(n+1), seen(width);
    for (int s = 1; s <= n; ++s) {
        if (k == 2) {
            g[s] = (s-1)%2;
        } else if (k >= 4) {
            g[s] = s-1;
        } else {
            // Enumerate each split into two or three heaps just once.
            for (int a = 1; a <= s/2; ++a) {
                seen[g[a]^g[s-a]] = s;
                for (int b = a; b <= (s-a)/2; ++b)
                    seen[g[a]^g[b]^g[s-a-b]] = s;
            }
            while (seen[g[s]] == s) ++g[s];
        }
    }

    std::vector dp(n+1, std::vector<int>(width));
    dp[0][0] = 1;
    int active = 1;
    for (int s = 1; s <= n; ++s) {
        while (active <= g[s]) active *= 2;
        for (int t = s; t <= n; ++t) {
            int limit = std::min(active, std::max(1, t-s));
            for (int v = 0; v < limit; ++v) {
                int dest = v^g[s];
                dp[t][dest] = (dp[t][dest]+dp[t-s][v]) % MOD;
            }
        }
    }
    long long total = 0;
    for (int v = 1; v < width; ++v) total += dp[n][v];
    return (int)(total%MOD);
}

long long solve(int n) {
    int width = 1;
    while (width < n) width *= 2;
    long long total = 0;
    for (int k = 2; k <= 4 && k <= n; ++k)
        total += (long long)wins(n, k, width)*(k == 4 ? n-3 : 1);
    return total%MOD;
}

int main() {
    std::cout << solve(200) << '\n';
}
