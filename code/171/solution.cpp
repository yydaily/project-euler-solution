#include <iomanip>
#include <iostream>
#include <vector>

int main() {
    constexpr int mod = 1000000000;
    // Count 19-digit strings, allowing leading zeros.
    std::vector<int> ways{1};
    for (int length = 1; length <= 19; ++length) {
        std::vector<int> next(81 * length + 1);
        for (int digit = 0; digit <= 9; ++digit) {
            int square = digit * digit;
            for (int s = 0; s <= 81 * (length - 1); ++s) {
                next[s + square] = (next[s + square] + ways[s]) % mod;
            }
        }
        ways.swap(next);
    }

    // Every position has the same digit sum as the units position.
    long long units = 0;
    for (int root = 1; root * root <= 20 * 81; ++root) {
        for (int digit = 1; digit <= 9; ++digit) {
            int rest = root * root - digit * digit;
            if (0 <= rest && rest <= 19 * 81) units += 1LL * digit * ways[rest];
        }
    }
    long long answer = units % mod * 111111111 % mod;
    std::cout << std::setfill('0') << std::setw(9) << answer << '\n';
}
