#include <algorithm>
#include <iostream>
#include <vector>

constexpr int limit = 12'000;

void extend(std::vector<int>& best, int product, int k, int start) {
    int last = 1 + (limit - k) / (product - 1);
    for (int factor = start; factor <= last; ++factor) {
        // k = product - sum + number of non-unit factors.
        int next_k = k + (product - 1) * (factor - 1);
        int value = product * factor;
        best[next_k] = std::min(best[next_k], value);
        // Any further factor must be at least this one.
        if (next_k + (value - 1) * (factor - 1) <= limit)
            extend(best, value, next_k, factor);
    }
}

int main() {
    std::vector<int> best(limit + 1);
    // [2, k] plus k - 2 ones gives a valid product of 2k.
    for (int k = 2; k <= limit; ++k)
        best[k] = 2 * k;
    for (int first = 2; 1 + (first - 1) * (first - 1) <= limit; ++first)
        extend(best, first, 1, first);

    std::vector<bool> seen(2 * limit + 1);
    int total = 0;
    for (int k = 2; k <= limit; ++k) {
        if (!seen[best[k]]) {
            seen[best[k]] = true;
            total += best[k];
        }
    }
    std::cout << total << '\n';
}
