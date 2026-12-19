#include <iostream>
#include <vector>
#include <iomanip>

long long solve(int n, int coins) {
    const int mod = 1000000000;
    std::vector<long long> count(5), dp(8);
    for (int i = 0; i < 9; ++i)
        count[i/2] += n/9+(i < n%9 ? 1 : 0);
    dp[0] = 1;
    for (int i = 0; i < 2*coins; ++i) {
        std::vector<long long> next(8);
        for (int v = 0; v < 8; ++v)
            for (int g = 0; g < 5; ++g)
                next[v] = (next[v]+count[g]*dp[v^g])%mod;
        dp.swap(next);
    }
    long long total = 0;
    for (int i = 1; i < 8; ++i) total += dp[i];
    return total%mod;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve(10000019, 100) << '\n';
}
