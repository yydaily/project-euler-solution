#include <iostream>

int main() {
    constexpr long long n = 1000, half = n / 2;
    // Sum a(a-1) and subtract a once more for every even a.
    std::cout << n * (n - 1) * (n + 1) / 3 - half * (half + 1) << '\n';
}
