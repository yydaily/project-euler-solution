#include <iostream>

long long choose(int n, int k) {
    if (k < 0 || k > n) return 0;
    long long value = 1;
    for (int i = 1; i <= k; ++i) value = value * (n - i + 1) / i;
    return value;
}

int main() {
    constexpr int n = 70 / 5;  // Crossings of each edge between headings.
    long long total = 0;
    for (int j = 0; j <= n; ++j) {
        // Orders of exits with the last turn fixed at a non-start heading.
        auto left = choose(n - 1, j - 1);
        auto right = choose(n - 1, j);
        // Each cut of the five-cycle gives one possible last-exit tree.
        for (int k = 0; k <= 4; ++k) {
            long long ways = choose(n, j);
            for (int i = 0; i < 4; ++i) ways *= i < k ? left : right;
            total += ways;
        }
    }
    std::cout << total << '\n';
}
