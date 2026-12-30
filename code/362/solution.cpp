#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>
using namespace std;
using i64 = long long;

i64 solve(i64 limit) {
    int root = sqrt(limit);
    vector<int> mu(root + 1, 1);
    vector<bool> prime(root + 1, true);
    for (int p = 2; p <= root; ++p) {
        if (!prime[p]) continue;
        for (int i = p; i <= root; i += p) {
            mu[i] *= -1;
            if (i > p) prime[i] = false;
        }
        for (i64 i = 1LL * p * p; i <= root; i += 1LL * p * p) mu[i] = 0;
    }

    int high = limit / (root + 1);
    int end = root + high + 1;
    vector<i64> dp(end);
    // Small x use a prefix count. Index end-i represents floor(limit/i).
    for (int x = 1; x <= root; ++x)
        dp[x] = dp[x - 1] + (mu[x] != 0);
    for (int d = 1; d <= root; ++d) {
        if (!mu[d]) continue;
        i64 bound = limit / (1LL * d * d);
        for (int i = 1; i <= high && i <= bound; ++i)
            dp[end - i] += mu[d] * (bound / i);
    }

    // Increasing x allows the smallest factor f to be used repeatedly.
    for (int f = root; f >= 2; --f) {
        if (!mu[f]) continue;
        i64 square = 1LL * f * f, skip = dp[f - 1];
        for (i64 x = square; x <= root; ++x)
            dp[x] += dp[x / f] - skip;
        i64 bound = limit / f;
        int split = high / f;
        for (int i = min<i64>(high, limit / square); i >= 1; --i) {
            int j = i <= split ? end - i * f : bound / i;
            dp[end - i] += dp[j] - skip;
        }
    }
    return dp.back() - 1;  // Exclude the singleton 1.
}

int main() {
    cout << solve(10'000'000'000LL) << '\n';
}
