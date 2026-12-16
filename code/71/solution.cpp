#include <iostream>

int main() {
    constexpr int limit = 1000000;
    // 3d - 7n = 1 gives (n, d) = (2 + 3k, 5 + 7k).
    int k = (limit - 5) / 7;
    std::cout << 2 + 3 * k << '\n';
}
