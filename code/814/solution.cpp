#include <iostream>
#include <array>
#include <vector>

constexpr int MOD = 998244353;

int solve(int n) {
    int answer = 0;
    for (int start = 0; start < 4; ++start) {
        std::vector<std::array<int,4>> dp(n+1), next(n+1);
        dp[0][start] = 1;
        for (int col = 0; col < 2*n; ++col) {
            for (auto& row : next) row.fill(0);
            for (int mask = 0; mask < 4; ++mask) {
                for (int left = 0; left < 4; ++left) {
                    for (int right = 0; right < 4; ++right) {
                        if (left & right) continue;
                        int match = mask & left;
                        int gain = (match & 1) + (match >> 1);
                        if ((left | right) == 0) ++gain;
                        for (int k = gain; k <= n; ++k) {
                            int sum = next[k][right] + dp[k-gain][mask];
                            next[k][right] = sum >= MOD ? sum-MOD : sum;
                        }
                    }
                }
            }
            dp.swap(next);
        }
        int end = (start >> 1) | ((start & 1) << 1);
        answer = (answer+dp[n][end])%MOD;
    }
    return answer;
}

int main() {
    std::cout << solve(1000) << '\n';
}
