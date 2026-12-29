#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    constexpr int limit = 1'000'000;
    // Add divisors containing p, reusing smaller multiples of p already updated.
    std::vector<int> sigma(limit + 1, 1);
    for (int p = 2; p <= limit; ++p)
        if (sigma[p] == 1)
            for (int m = 1; m <= limit / p; ++m)
                sigma[p * m] += p * sigma[m];

    // Positive = divisor sum, negative = negated 1-based position, zero = finished.
    std::vector<int> path;
    int best_length = 0, best_member = 0;
    for (int start = 1; start <= limit; ++start) {
        if (sigma[start] == 0)
            continue;
        path.clear();
        int value = start;
        while (value > 0 && value <= limit && sigma[value] > 0) {
            path.push_back(value);
            int successor = sigma[value] - value;
            sigma[value] = -static_cast<int>(path.size());
            value = successor;
        }

        if (value > 0 && value <= limit && sigma[value] < 0) {
            int first = -sigma[value] - 1;
            int length = static_cast<int>(path.size()) - first;
            int member = *std::min_element(path.begin() + first, path.end());
            if (length > best_length || (length == best_length && member < best_member)) {
                best_length = length;
                best_member = member;
            }
        }
        for (int node : path)
            sigma[node] = 0;
    }
    std::cout << best_member << '\n';
}
