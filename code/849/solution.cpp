#include <iostream>
#include <algorithm>
#include <vector>
int solve(int n) {
    const int mod = 1000000007, mean = 2*(n-1);
    int cap = n*n/2;
    std::vector<std::vector<int>> dp(n+1, std::vector<int>(cap+1));
    dp[0][0] = 1;
    // Count the positive deficits on either side of the mean.
    for (int gap = mean; gap > 0; --gap) {
        for (int k = 1; k <= n-(gap+1)/2; ++k) {
            int high = std::min(2*k*(n-k), gap+2*(k-1)*(n-k+1));
            for (int d = k*gap; d <= high; ++d) {
                int count = dp[k][d]+dp[k-1][d-gap];
                dp[k][d] = count >= mod ? count-mod : count;
            }
        }
    }

    long long answer = 0;
    for (int d = 0; d <= cap; ++d) {
        long long prefix = 0;
        for (int k = 0; k <= n; ++k) {
            prefix = (prefix+dp[k][d]) % mod;
            answer = (answer+prefix*dp[n-k][d]) % mod;
        }
    }
    return (int)answer;
}

int main() {
    std::cout << solve(100) << '\n';
}
