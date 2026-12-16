#include <algorithm>
#include <iostream>
#include <vector>

constexpr int limit = 12'000;

void extend(std::vector<int>& best, int product, int k, int start) {
    for (int factor = start; product * factor <= 2 * limit; ++factor) {
        // k = product - sum + number of non-unit factors.
        int next_k = k + (product - 1) * (factor - 1);
        if (next_k > limit)
            break;
        int value = product * factor;
        best[next_k] = std::min(best[next_k], value);
        extend(best, value, next_k, factor);
    }
}

int main() {
    std::vector<int> best(limit + 1);
    // [2, k] plus k - 2 ones gives a valid product of 2k.
    for (int k = 2; k <= limit; ++k)
        best[k] = 2 * k;
    for (int first = 2; first * first <= 2 * limit; ++first)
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
