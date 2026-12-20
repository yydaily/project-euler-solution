#include <iostream>
#include <vector>
#include <array>
#include <cmath>
#include <algorithm>

int solve(int n) {
    long long state = 1, height = 0;
    std::vector<std::array<int, 3>> trolls(n);
    for (int i = 0; i < n; ++i) {
        for (int j = 0; j < 3; ++j) {
            trolls[i][j] = (int) (state % 101) + 50;
            state = state * 5 % 1000000007;
        }
        height += trolls[i][0];
        trolls[i][1] += trolls[i][0];
    }
    std::sort(trolls.begin(), trolls.end(), [](auto a, auto b) { return a[1] < b[1]; });
    int depth = (int) std::sqrt(height * height / 2) + 1;
    int slack = (int) height - depth, best = 0;
    std::vector<int> dp(slack + 301);
    for (const auto& a : trolls) {
        for (int t = slack + a[1]; t >= a[0]; --t) {
            dp[t] = std::max(dp[t], dp[t - a[0]] + a[2]);
            best = std::max(best, dp[t]);
        }
    }
    return best;
}

int main() {
    std::cout << solve(1000) << '\n';
}
