#include <iostream>
#include <vector>
#include <iomanip>

long long solve(int last) {
    const int mod = 1000000000;
    std::vector<int> fib(last+1);
    fib[1] = 1;
    for (int k = 2; k <= last; ++k) fib[k] = fib[k-1]+fib[k-2];

    int n = fib[last];
    std::vector<bool> composite(n+1);
    std::vector<long long> dp(n+1);
    dp[0] = 1;
    for (int p = 2; p <= n; ++p) {
        if (composite[p]) continue;
        if (p <= n/p)
            for (int j = p*p; j <= n; j += p) composite[j] = true;
        // Above n-p only the requested sums can still matter.
        for (int j = p; j <= n-p; ++j)
            dp[j] = (dp[j]+p*dp[j-p]) % mod;
        for (int k = last; k >= 2 && fib[k] > n-p && fib[k] >= p; --k) {
            int j = fib[k];
            dp[j] = (dp[j]+p*dp[j-p]) % mod;
        }
    }
    long long answer = 0;
    for (int k = 2; k <= last; ++k) answer += dp[fib[k]];
    return answer % mod;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve(24) << '\n';
}
