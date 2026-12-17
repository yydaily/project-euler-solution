#include <iostream>

long long choose(int n, int k) {
    long long result = 1;
    for (int i = 1; i <= k; ++i)
        result = result * (n - i + 1) / i;
    return result;
}

int main() {
    constexpr int digits = 100;
    long long increasing = choose(digits + 9, 9) - 1;
    long long decreasing = choose(digits + 10, 10) - 1 - digits;
    // Nine constant-digit numbers of each length belong to both groups.
    std::cout << increasing + decreasing - 9 * digits << '\n';
}
