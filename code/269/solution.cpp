#include <array>
#include <iostream>
#include <map>

using State = std::array<int, 3>;

long long count(State roots, int k) {
    std::map<State, long long> dp;
    dp[{}] = 1;
    for (int pos = 0; pos < 16; ++pos) {
        std::map<State, long long> next;
        for (auto [carry, ways] : dp) {
            for (int d = (pos == 0); d <= 9; ++d) {
                State out{};
                int i = 0;
                for (; i < k; ++i) {
                    int v = carry[i] + d;
                    if (v % roots[i] != 0) break;
                    out[i] = -v / roots[i];
                }
                if (i == k) next[out] += ways;
            }
        }
        dp.swap(next);
    }
    return dp[{}];
}

int main() {
    // Nonzero last digit is divisible by the product of the distinct roots.
    long long total = 1000000000000000LL;
    for (int a = 1; a <= 9; ++a) {
        total += count({a}, 1);
        for (int b = a + 1; a * b <= 9; ++b) {
            total -= count({a, b}, 2);
            for (int c = b + 1; a * b * c <= 9; ++c)
                total += count({a, b, c}, 3);
        }
    }
    std::cout << total << '\n';
}
