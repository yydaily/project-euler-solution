#include <iostream>

int main() {
    // 10^25 consists of the bits of 5^25 followed by 25 zero bits.
    long long n = 1;
    for (int i = 0; i < 25; ++i) n *= 5;
    long long bit = 1;
    while (bit <= n / 2) bit *= 2;

    // For the prefix m, keep f(m) and f(m-1), starting with f(-1) = 0.
    long long current = 1, previous = 0;
    for (; bit; bit >>= 1) {
        if (n & bit) previous += current;
        else current += previous;
    }
    std::cout << current + 25 * previous << '\n';
}
