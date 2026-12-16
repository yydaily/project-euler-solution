#include <cstdio>

constexpr long long split = 100'000;
constexpr long long mod   = split * split;

long long multiplyMod(long long a, long long b) {
    // The product of the two high parts is a multiple of 10^10.
    // Each remaining product has a factor below 10^5, so it fits in 64 bits.
    long long low = a % split;
    return (low * b + (a - low) * (b % split)) % mod;
}

long long selfPower(int n) {
    long long result = 1, base = n;
    for (int exponent = n; exponent > 0; exponent >>= 1) {
        if (exponent & 1)
            result = multiplyMod(result, base);
        base = multiplyMod(base, base);
    }
    return result;
}

long long lastTenDigits(int limit) {
    long long sum = 0;
    for (int n = 1; n <= limit; ++n) {
        // Multiples of 10 contribute at least ten trailing zeros.
        if (n % 10 != 0)
            sum += selfPower(n);
    }
    return sum % mod;
}

int main() {
    std::printf("%010lld\n", lastTenDigits(1000));
}
