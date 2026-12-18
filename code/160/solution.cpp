#include <array>
#include <iomanip>
#include <iostream>

constexpr int mod = 3125;  // 5^5

int power(int base, long long exponent) {
    int result = 1;
    while (exponent > 0) {
        if (exponent & 1) result = result * base % mod;
        base = base * base % mod;
        exponent /= 2;
    }
    return result;
}

int main() {
    std::array<int, mod + 1> prefix{};
    prefix[0] = 1;
    for (int i = 1; i <= mod; ++i) {
        int factor = i % 5 == 0 ? 1 : i;
        prefix[i] = prefix[i - 1] * factor % mod;
    }

    int unit = 1;
    long long fives = 0;
    for (long long n = 1000000000000LL; n > 0; n /= 5) {
        // Each complete block has product -1 modulo 5^5.
        if ((n / mod) % 2) unit = mod - unit;
        unit = unit * prefix[n % mod] % mod;
        fives += n / 5;
    }

    // The result is divisible by 32. Solve for its quotient modulo 3125.
    int inverse_two = (mod + 1) / 2;
    int k = unit * power(inverse_two, fives + 5) % mod;
    std::cout << std::setfill('0') << std::setw(5) << 32 * k << '\n';
}
