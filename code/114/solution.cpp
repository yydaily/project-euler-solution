#include <array>
#include <iostream>

int main() {
    constexpr int minimum = 3, length = 50;
    std::array<long long, minimum> recent;
    recent.fill(1);
    long long ways = 1, red = 1;
    for (int n = minimum; n <= length; ++n) {
        ways += red;
        // Add endings with a new minimum-length block for the next row.
        red += recent[n % minimum];
        recent[n % minimum] = ways;
    }
    std::cout << ways << '\n';
}
