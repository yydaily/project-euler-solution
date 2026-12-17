#include <array>
#include <iostream>

int main() {
    constexpr int minimum = 50, limit = 1'000'000;
    std::array<long long, minimum> recent;
    recent.fill(1);
    long long ways = 1, red = 1;
    for (int n = minimum;; ++n) {
        ways += red;
        if (ways > limit) {
            std::cout << n << '\n';
            return 0;
        }
        // Read F(n - minimum) before replacing it with F(n).
        red += recent[n % minimum];
        recent[n % minimum] = ways;
    }
}
