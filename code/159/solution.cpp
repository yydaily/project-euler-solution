#include <algorithm>
#include <iostream>
#include <numeric>
#include <vector>

int main() {
    constexpr int limit = 1000000;
    std::vector<int> best(limit);
    for (int n = 2; n < limit; ++n) best[n] = (n - 1) % 9 + 1;

    // The larger factor b is already optimal when its turn arrives.
    for (int b = 2; 2 * b < limit; ++b) {
        int upper = std::min(b, (limit - 1) / b);
        for (int a = 2; a <= upper; ++a) {
            best[a * b] = std::max(best[a * b], best[a] + best[b]);
        }
    }
    std::cout << std::accumulate(best.begin(), best.end(), 0LL) << '\n';
}
