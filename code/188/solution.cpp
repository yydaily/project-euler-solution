#include <iomanip>
#include <iostream>

constexpr int modulus = 100000000;

int power(int exponent) {
    long long base = 1777, result = 1;
    while (exponent > 0) {
        if (exponent & 1) result = result * base % modulus;
        base = base * base % modulus;
        exponent >>= 1;
    }
    return static_cast<int>(result);
}

int main() {
    int value = 1;
    for (int height = 1; height <= 1855; ++height) {
        // The period of powers of 1777 modulo 10^8 divides 10^8.
        int next = power(value);
        if (next == value) break;
        value = next;
    }
    std::cout << std::setfill('0') << std::setw(8) << value << '\n';
}
