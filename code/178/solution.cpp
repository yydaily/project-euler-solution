#include <array>
#include <iostream>
#include <numeric>

// Count step numbers confined to [low, high], with no leading zero.
long long count(int low, int high) {
    std::array<long long, 10> ways{};
    for (int d = low; d <= high; ++d) ways[d] = d != 0;
    long long total = 0;
    for (int length = 1; length <= 40; ++length) {
        total += std::accumulate(ways.begin(), ways.end(), 0LL);
        std::array<long long, 10> next{};
        for (int d = low; d < high; ++d) {
            next[d] += ways[d + 1];
            next[d + 1] += ways[d];
        }
        ways = next;
    }
    return total;
}

int main() {
    // Visiting 0 and 9 forces a visit to every digit in between.
    std::cout << count(0, 9) - count(1, 9) - count(0, 8) + count(1, 8) << '\n';
}
