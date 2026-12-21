#include <iostream>
#include <algorithm>
#include <vector>
int solve(int n) {
    const int mod = 1000000007, mean = 2*(n-1);
    std::vector<std::vector<int>> dp(n+1, std::vector<int>(n*mean+1));
    dp[0][0] = 1;
    for (int v = 0; v <= 2*mean; ++v) {
        for (int k = 1; k <= n; ++k) {
            int low = std::max(2*k*(k-1), v+2*(k-1)*(k-2));
            int high = std::min(std::min(k*v, k*mean),
                                std::min(v+(k-1)*mean, n*mean-(n-k)*v));
            for (int s = low; s <= high; ++s) {
                int count = dp[k][s]+dp[k-1][s-v];
                dp[k][s] = count >= mod ? count-mod : count;
            }
        }
    }
    return dp[n][n*mean];
}

int main() {
    std::cout << solve(100) << '\n';
}
