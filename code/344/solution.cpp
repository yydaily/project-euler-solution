#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

vector<i64> binom(int n, i64 mod) {
    vector<i64> row(n + 1);
    row[0] = 1;
    for (int i = 1; i <= n; ++i) {
        for (int j = i; j > 0; --j) row[j] = (row[j] + row[j - 1]) % mod;
    }
    return row;
}

i64 countGaps(int total, int active, int freeCount, i64 mod) {
    int size = active + freeCount;
    auto left = binom(active, mod), right = binom(freeCount, mod);
    vector<i64> choices(size + 1), dp(size + 1);
    for (int a = 0; a <= active; a += 2) {
        for (int b = 0; b <= freeCount; ++b) {
            choices[a + b] = (choices[a + b] + left[a] * right[b]) % mod;
        }
    }
    dp[0] = 1;
    for (; total > 0; total /= 2) {
        vector<i64> next(size + 1);
        for (int carry = 0; carry <= size; ++carry) {
            for (int ones = (total ^ carry) & 1; ones <= size; ones += 2) {
                int dest = (carry + ones) / 2;
                next[dest] = (next[dest] + dp[carry] * choices[ones]) % mod;
            }
        }
        dp = next;
    }
    return dp[0];
}

// For even c, the first gap is active.
i64 wins(int n, int c, i64 mod) {
    int gaps = n - c - 1, k = c / 2 + 1;
    i64 all = (c + 1) * countGaps(gaps, 0, 2 * k, mod);
    i64 ordinary = countGaps(gaps, k, k, mod);
    i64 shifted = countGaps(gaps + 1, k, k, mod) - countGaps(gaps + 1, k - 1, k, mod);
    return ((all - ordinary - (c - 1) * shifted) % mod + mod) % mod;
}

i64 solve() {
    const i64 p = 1000003, q = 1000033;
    i64 a = wins(1000000, 100, p), b = wins(1000000, 100, q);
    // 233341 is the inverse of p modulo q.
    return a + p * (((b - a + q) * 233341) % q);
}

int main() {
    cout << solve() << '\n';
}
