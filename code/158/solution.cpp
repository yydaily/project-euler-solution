#include <algorithm>
#include <iostream>

int main() {
    long long best = 0, choose = 1;
    for (int n = 1; n <= 26; ++n) {
        choose = choose * (27 - n) / n;
        // Split into two decreasing runs, excluding all n+1 decreasing cuts.
        long long ways = (1LL << n) - n - 1;
        best = std::max(best, choose * ways);
    }
    std::cout << best << '\n';
}
