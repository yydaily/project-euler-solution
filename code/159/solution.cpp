#include <algorithm>
#include <iostream>
#include <numeric>
#include <vector>

int main() {
    constexpr int limit = 1000000;
    std::vector<int> best(limit);
    for (int n = 2; n < limit; ++n) best[n] = (n - 1) % 9 + 1;

    for (int a = 2; a * a < limit; ++a) {
        int score = best[a];
        if (score > (a - 1) % 9 + 1) continue;  // A better split rules out a as a single factor.
        for (int b = a; a * b < limit; ++b) {
            best[a * b] = std::max(best[a * b], score + best[b]);
        }
    }
    std::cout << std::accumulate(best.begin(), best.end(), 0LL) << '\n';
}
