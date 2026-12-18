#include <iostream>
#include <vector>

constexpr long long mod = 14'348'907;  // 3^15
struct Group {
    long long count = 0, sum = 0;
};

int main() {
    std::vector<Group> groups{{1, 0}};
    long long answer = 45, place = 1;
    for (int width = 1; width <= 23; ++width) {
        std::vector<Group> next(groups.size() + 9);
        for (std::size_t s = 0; s < groups.size(); ++s) {
            auto [count, sum] = groups[s];
            for (int digit = 0; digit <= 9; ++digit) {
                auto& g = next[s + digit];
                g.count = (g.count + count) % mod;
                g.sum = (g.sum + 10 * sum + digit * count) % mod;
            }
        }

        place = place * 10 % mod;
        for (std::size_t s = 0; s < next.size(); ++s) {
            auto [rc, rs] = next[s];
            // Remove strings starting with zero only from the left half.
            long long lc = rc, ls = rs;
            if (s < groups.size()) {
                lc = (lc - groups[s].count + mod) % mod;
                ls = (ls - groups[s].sum + mod) % mod;
            }
            long long left = ls * rc % mod * place % mod;
            long long right = lc * rs % mod;
            long long even = left + right;
            long long odd = 100 * left + 10 * right + 45 * (lc * rc % mod) * place;
            answer = (answer + even + odd) % mod;
        }
        groups.swap(next);
    }
    std::cout << answer << '\n';
}
