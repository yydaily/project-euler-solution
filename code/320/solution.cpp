#include <iostream>
#include <vector>
#include <algorithm>

using namespace std;
using i64 = long long;

const i64 POWER = 1234567890;
const i64 MOD = 1000000000000000000LL;

i64 inverse(int p, i64 target) {
    // A block of p^j contributes weight = 1 + p + ... + p^(j-1).
    i64 weight = 1;
    while (weight * p + 1 <= target) weight = weight * p + 1;
    i64 result = 0;
    while (target > 0) {
        result += (target / weight) * (weight * (p - 1) + 1);
        target %= weight;
        weight /= p;
    }
    return result;
}

i64 solve(int limit) {
    vector<int> divisor(limit + 1);
    for (int p = 2; p <= limit; ++p) {
        if (divisor[p] != 0) continue;
        for (int j = p; j <= limit; j += p) divisor[j] = p;
    }

    vector<i64> need(limit + 1);
    i64 best = 0, total = 0;
    for (int i = 2; i <= limit; ++i) {
        int x = i;
        while (x > 1) {
            int p = divisor[x];
            while (x % p == 0) {
                need[p] += POWER;
                x /= p;
            }
            // The base-p digit sum of best is at most 64*(p-1).
            if ((need[p] + 64) * (p - 1) > best) best = max(best, inverse(p, need[p]));
        }
        if (i >= 10) total = (total + best) % MOD;
    }
    return total;
}

int main() {
    cout << solve(1000000) << '\n';
}
