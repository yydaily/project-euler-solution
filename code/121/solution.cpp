#include <algorithm>
#include <iostream>
#include <numeric>

int main() {
    constexpr int turns = 15, maxRed = (turns - 1) / 2;
    long long weights[maxRed + 1] = {1};
    long long denominator = 1;
    for (int t = 1; t <= turns; ++t) {
        denominator *= t + 1;
        // One blue disc keeps the count unchanged, t red discs increase it.
        for (int r = std::min(t, maxRed); r > 0; --r)
            weights[r] += t * weights[r - 1];
    }
    long long winning = std::accumulate(weights, weights + maxRed + 1, 0LL);
    std::cout << denominator / winning << '\n';
}
