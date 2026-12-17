#include <algorithm>
#include <array>
#include <iostream>
#include <map>
#include <vector>

constexpr int n = 200000, block = 625;  // Four base-5 digits.

std::vector<int> digit_sums(int base) {
    std::vector<int> sums(n + 1);
    for (int i = 1; i <= n; ++i) sums[i] = sums[i / base] + i % base;
    return sums;
}

int main() {
    auto binary = digit_sums(2), five = digit_sums(5);
    int need2 = binary[n] + 12, need5 = five[n] + 48;
    long long total = 0;
    for (int carry = 0; carry <= 2; ++carry) {
        int low = n % block + carry * block, high = n / block - carry;
        std::map<int, std::vector<std::array<int, 3>>> groups;
        for (int a = 0; a < block; ++a) {
            for (int b = std::max(0, low - a - block + 1); b <= std::min(block - 1, low - a); ++b) {
                int c = low - a - b;
                groups[five[a] + five[b] + five[c]].push_back({a, b, c});
            }
        }

        // Only the high parts are sorted. Low triples are ordered.
        for (int x = 0; 3 * x <= high; ++x) {
            for (int y = x; 2 * y <= high - x; ++y) {
                int z = high - x - y;
                int threshold = need5 - five[x] - five[y] - five[z];
                int count = 0;
                for (const auto& [weight, triples] : groups) {
                    if (weight < threshold) continue;
                    for (auto [a, b, c] : triples) {
                        count += binary[x * block + a] + binary[y * block + b]
                               + binary[z * block + c] >= need2;
                    }
                }
                int ways = x == z ? 1 : (x == y || y == z ? 3 : 6);
                total += count * ways;
            }
        }
    }
    std::cout << total << '\n';
}
