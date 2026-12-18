#include <iostream>
#include <vector>

long long factor_sum(int n, int k) {
    // Index i represents the odd number 2*i + 1.
    std::vector<bool> composite((n + 1) / 2);
    for (int p = 3; p * p <= n; p += 2) {
        if (composite[p / 2]) continue;
        for (int j = p * p; j <= n; j += 2 * p) composite[j / 2] = true;
    }
    long long total = 0;
    for (int p = 2; p <= n; p += (p == 2 ? 1 : 2)) {
        if (p != 2 && composite[p / 2]) continue;
        for (long long power = p; power <= n; power *= p) {
            total += p * (n / power - k / power - (n - k) / power);
        }
    }
    return total;
}

int main() {
    std::cout << factor_sum(20'000'000, 15'000'000) << '\n';
}
