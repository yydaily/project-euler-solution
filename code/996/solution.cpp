#include <iostream>
#include <algorithm>
using I = long long;
const I MOD = 1234567891;

I inverse(I x) {
    if (x == 1) return 1;
    return MOD - MOD / x * inverse(MOD % x) % MOD;
}

I solve(int n, int days) {
    I run[124][124] = {};
    I dp[124][124] = {};
    I poly[125] = {};
    poly[0] = 1;
    for (int k = 1; k <= n; ++k) {
        // poly contains the coefficients of (2+y)^(k-1).
        for (int i = k; i <= n; ++i) {
            run[i][k] = poly[i-k];
            if (i > k) run[i][k] += poly[i-k-1];
            run[i][k] %= MOD;
        }
        run[k][k] = (run[k][k] - k + MOD) % MOD;
        for (int j = k; j > 0; --j) {
            poly[j] = (2 * poly[j] + poly[j-1]) % MOD;
        }
        poly[0] = 2 * poly[0] % MOD;
    }

    dp[0][0] = 1;
    for (int i = 1; i <= n; ++i) {
        for (int k = 0; k <= i; ++k) dp[i][k] = dp[i-1][k];
        for (int len = 2; len <= i; ++len) {
            int before = std::max(0, i-len-1);
            for (int k = (len+1)/2; k <= len; ++k) {
                for (int j = 0; j <= before; ++j) {
                    dp[i][k+j] = (dp[i][k+j] + run[len][k] * dp[before][j]) % MOD;
                }
            }
        }
    }
    I answer = 0;
    I choose = 1;
    for (int k = 0; k <= n; ++k) {
        answer = (answer + dp[n][k] * choose) % MOD;
        choose = choose * (days/2-k) % MOD * inverse(k+1) % MOD;
    }
    return answer;
}

int main() {
    std::cout << solve(123, 4567891) << '\n';
}
