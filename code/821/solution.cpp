#include <iostream>
#include <array>
#include <stdexcept>
#include <algorithm>

using Costs = std::array<int, 6>;
constexpr int masks[] = {0,1,2,4,5};

Costs strip(long long limit, int step, int cross) {
    if (!limit) return {};
    Costs next = strip(limit/step, step, cross), cost;
    int full = (limit >= cross*cross ? 7 : limit >= cross ? 3 : 1);
    for (int a = 0; a < 6; ++a) {
        cost[a] = 100;
        for (int b : masks) {
            if (b > full || (a & (b | 2*b)) != 0) continue;
            int gaps = __builtin_popcount(full & ~(a | b | 2*b));
            cost[a] = std::min(cost[a], gaps+next[b]);
        }
    }
    return cost;
}

int boundary(long long limit) {
    Costs right = strip(limit/8,2,3), top = strip(limit/27,3,2);
    int full = 0, best = 100;
    for (int i = 0; i < 3; ++i) {
        for (int j = 0, v = 1 << i; j < 3; ++j, v *= 3) {
            if (v <= limit) full |= 1 << (3*i+j);
        }
    }
    for (int a : masks) for (int b : masks) for (int c : masks) {
        int marked = a | (b << 3) | (c << 6);
        if ((a & (b | 2*b)) != 0 || (b & (c | 2*c)) != 0 || (marked & ~full) != 0) continue;
        int cover = marked | (marked << 3) | ((marked & 0333) << 1);
        int row = (a >> 2) | ((b >> 2) << 1) | ((c >> 2) << 2);
        int cost = __builtin_popcount(full & ~cover) + right[c] + top[row];
        best = std::min(best, cost);
    }
    return best;
}

int loss(long long limit) {
    if (limit < 54) return (limit >= 6 ? 1 : 0) + (limit >= 24 ? 1 : 0);
    int holes = 0;
    for (long long v = 6; v <= limit; v *= 8) ++holes;
    for (long long v = 9; v <= limit; v *= 27) ++holes;
    return holes;
}

long long solve(long long n) {
    long long total = n;
    for (long long two = 1; two <= n; two *= 2) {
        for (long long v = two; v <= n; v *= 3) {
            if (loss(v) == loss(v-1)) continue;
            if (boundary(v) != loss(v)) throw std::logic_error("Bounds differ");
            long long q = n/v;
            total -= q - q/2 - q/3 + q/6;
        }
    }
    return total;
}

int main() {
    std::cout << solve(10000000000000000) << '\n';
}
