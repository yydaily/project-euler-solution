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
        std::set<int> targets;
        auto add = [&](int num, int den) {
            if (size < 4)
                results[mask].insert(reduce(num, den));
            else if (num % den == 0 && num / den > 0)
                targets.insert(num / den);
        };
        // Split at the last operation, including the two-pair grouping.
        for (int left = (mask - 1) & mask; left; left = (left - 1) & mask) {
            int right = mask ^ left;
            if (left > right)
                continue;
            for (auto [a, b] : results[left]) {
                for (auto [c, d] : results[right]) {
                    add(a * d + b * c, b * d);
                    add(a * c, b * d);
                    add(a * d - b * c, b * d);
                    add(b * c - a * d, b * d);
                    if (c != 0)
                        add(a * d, b * c);
                    if (a != 0)
                        add(b * c, a * d);
                }
            }
        }
        if (size == 4) {
            int n = 0;
            while (targets.count(n + 1))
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
