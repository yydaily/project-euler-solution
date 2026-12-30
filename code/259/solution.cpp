#include <cstdint>
#include <iostream>
#include <numeric>
#include <string>
#include <unordered_set>

struct Fraction {
    long long p, q;
    bool operator==(const Fraction& other) const {
        return p == other.p && q == other.q;
    }
};

struct Hash {
    std::size_t operator()(Fraction f) const {
        return std::uint64_t(f.p) * 0x9e3779b97f4a7c15ULL + f.q;
    }
};

int main() {
    const std::string digits = "123456789";
    std::unordered_set<Fraction, Hash> dp[9][10];
    for (int len = 1; len <= 9; ++len) {
        for (int l = 0; l + len <= 9; ++l) {
            int r = l + len;
            auto& values = dp[l][r];
            values.insert({std::stoll(digits.substr(l, len)), 1});
            auto add = [&](long long p, long long q) {
                // Only the complete expression must be a positive integer.
                if (len == 9) {
                    if (p % q == 0 && p / q > 0) values.insert({p / q, 1});
                    return;
                }
                // For non-integers only multiplication or a reciprocal can work.
                if (len == 8) {
                    long long digit = (l == 0 ? digits.back() : digits.front()) - '0';
                    if (digit * p % q != 0 && (l == 0 || digit * q % p != 0)) return;
                }
                long long g = std::gcd(p, q);
                if (q < 0) g = -g;
                values.insert({p / g, q / g});
            };
            for (int k = l + 1; k < r; ++k) {
                for (auto [a, b] : dp[l][k]) {
                    for (auto [c, d] : dp[k][r]) {
                        add(a * d + b * c, b * d);
                        add(a * d - b * c, b * d);
                        add(a * c, b * d);
                        if (c != 0) add(a * d, b * c);
                    }
                }
            }
        }
    }
    long long total = 0;
    for (auto f : dp[0][9]) total += f.p;
    std::cout << total << '\n';
}
