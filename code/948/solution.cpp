#include <iostream>
#include <vector>
long long solve(int n) {
    std::vector<long long> dp(n+1);
    dp[0] = 1;
    for (int len = 0; len < n-2; ++len) {
        std::vector<long long> next(n+1);
        for (int h = 0; h <= len; ++h) {
            next[h+1] += dp[h];
            if (h > 0) next[h-1] += dp[h];
        }
        dp = next;
    }
    long long paths = 0;
    for (long long x : dp) paths += x;
    return (1LL << n) - 4*paths + dp[0];
}

int main() {
    std::cout << solve(60) << '\n';
}
