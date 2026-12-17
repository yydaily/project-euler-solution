#include <array>
#include <bitset>
#include <iostream>
#include <numeric>

// The six-element optimum has sum 115 and middle element 20.
constexpr int ceiling_sum = 115 + 7 * 20;
using Sums = std::bitset<ceiling_sum + 1>;

struct Search {
    std::array<int, 7> a{}, best{};
    int best_sum = ceiling_sum + 1;

    void visit(int i, int start, int total, Sums sums) {
        if (i == 7) {
            best_sum = total;
            best = a;
            return;
        }
        int left = 7 - i;
        for (int x = start; total + left * x + left * (left - 1) / 2 < best_sum; ++x) {
            // Complete the prefix as cheaply as possible: x, x+1, ...
            std::iota(a.begin() + i, a.end(), x);
            int small = a[0], large = 0;
            for (int k = 1; k <= i && k <= 3; ++k) {
                small += a[k];
                large += a[7 - k];
                if (small <= large)
                    return;
            }
            Sums shifted = sums << x;
            if ((sums & shifted).none())
                visit(i + 1, x + 1, total + x, sums | shifted);
        }
    }
};

int main() {
    Search search;
    search.visit(0, 1, 0, Sums(1));
    for (int x : search.best)
        std::cout << x;
    std::cout << '\n';
}
