#include <iostream>

long long choose(int n, int k) {
    long long result = 1;
    for (int i = 1; i <= k; ++i)
        result = result * (n - i + 1) / i;
    return result;
}

int main() {
    constexpr int n = 12;
    long long total = 0;
    for (int k = 2; 2 * k <= n; ++k) {
        long long splits = choose(2 * k, k);
        // Remove the Catalan number of pairs ordered componentwise.
        total += choose(n, 2 * k) * (splits / 2 - splits / (k + 1));
    }
    std::cout << total << '\n';
}
