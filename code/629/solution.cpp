#include <iostream>
#include <vector>
#include <stdexcept>

const int MOD = 1000000007;

int wins(int n, int k, int width) {
    std::vector<int> g(n+1);
    std::vector reach(k+1, std::vector(n+1, std::vector<char>(width)));
    for (int s = 1; s <= n; ++s) {
        for (int p = 2; p <= k; ++p)
            for (int a = 1; a < s; ++a)
                for (int v = 0; v < width; ++v)
                    if (reach[p-1][s-a][v]) reach[p][s][v^g[a]] = true;
        for (int v = 0; v < width; ++v) {
            bool found = false;
            for (int p = 2; p <= k; ++p)
                if (reach[p][s][v]) found = true;
            if (!found) {
                g[s] = v;
                break;
            }
        }
        if (k == 4 && g[s] != s-1) throw std::logic_error("unexpected Grundy value");
        reach[1][s][g[s]] = true;
    }

    std::vector dp(n+1, std::vector<int>(width));
    dp[0][0] = 1;
    for (int s = 1; s <= n; ++s)
        for (int t = s; t <= n; ++t)
            for (int v = 0; v < width; ++v)
                dp[t][v] = (dp[t][v]+dp[t-s][v^g[s]]) % MOD;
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
