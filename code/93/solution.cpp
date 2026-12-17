#include <bitset>
#include <iostream>
#include <numeric>
#include <set>
#include <utility>
#include <vector>

using Fraction = std::pair<int, int>;

Fraction reduce(int num, int den) {
    int g = std::gcd(num, den);
    if (den < 0)
        g = -g;
    return {num / g, den / g};
}

int main() {
    std::vector<std::set<Fraction>> results(1 << 10);
    for (int d = 0; d < 10; ++d)
        results[1 << d].emplace(d, 1);

    int longest = 0, best = 0;
    for (int mask = 1; mask < (1 << 10); ++mask) {
        int size = std::bitset<10>(mask).count();
        if (size < 2 || size > 4)
            continue;
        auto& values = results[mask];
        // Split at the last operation, including the two-pair grouping.
        for (int left = (mask - 1) & mask; left; left = (left - 1) & mask) {
            int right = mask ^ left;
            if (left > right)
                continue;
            for (auto [a, b] : results[left]) {
                for (auto [c, d] : results[right]) {
                    values.insert(reduce(a * d + b * c, b * d));
                    values.insert(reduce(a * c, b * d));
                    values.insert(reduce(a * d - b * c, b * d));
                    values.insert(reduce(b * c - a * d, b * d));
                    if (c != 0)
                        values.insert(reduce(a * d, b * c));
                    if (a != 0)
                        values.insert(reduce(b * c, a * d));
                }
            }
        }
        if (size == 4) {
            int n = 0;
            while (values.count({n + 1, 1}))
                ++n;
            if (n > longest) {
                longest = n;
                best = mask;
            }
        }
    }
    for (int d = 0; d < 10; ++d)
        if (best & (1 << d))
            std::cout << d;
    std::cout << '\n';
}
