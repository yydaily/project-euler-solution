#include <algorithm>
#include <iostream>
#include <numeric>

using i64 = long long;

i64 duplicate(i64 side, i64 k, i64 sum, i64 low, i64 high) {
    if (side >= 0 || k * k % side != 0) return 0;
    i64 twice = sum + k * k / side;
    return twice % 2 == 0 && 2 * low <= twice && twice <= 2 * high ? 1 : 0;
}

i64 contribution(i64 k, i64 u, i64 v, i64 x) {
    // Count the endpoint angles together by reflection.
    i64 p = k - u, q = v - k;
    i64 lo = std::max(-x, q - x);
    i64 hi = (p > 0 ? (p + 1) / 2 : p / 2) - 1;
    i64 total = 2 * std::max(0LL, hi - lo + 1);
    i64 low = std::max(1 - (k + u + 1) / 2, k + v - x);
    i64 high = std::min((k + v - 1) / 2, x - k - u);
    total += std::max(0LL, high - low + 1);
    return total - duplicate(p, k, p + q, lo, hi)
                 - 2 * duplicate(q, k, p + q, lo, hi);
}

i64 solve(i64 limit, i64 x) {
    i64 total = 0, cap = 2 * x + limit;
    for (i64 a = 1; a <= limit && a * a <= cap; a += 2) {
        for (i64 b = 1; a * b <= limit && 2 * b * b <= cap; ++b) {
            if (std::gcd(a, b) != 1) continue;
            i64 u = a * a, v = 2 * b * b, k = a * b;
            i64 end = std::min(limit / k, cap / std::max(u, v));
            for (i64 t = 1; t <= end; ++t) {
                total += contribution(t * k, t * u, t * v, x);
                total += contribution(t * k, t * v, t * u, x);
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(1000000, 1000000000) << '\n';
}
