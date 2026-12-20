#include <iostream>
#include <vector>
#include <iomanip>

long long multiply(long long a, long long b, long long mod) {
    long long result = 0;
    for (; b > 0; b >>= 1) {
        if ((b & 1) != 0) result = (result + a) % mod;
        a = 2 * a % mod;
    }
    return result;
}

long long digits(long long n) {
    long long end = n + 9, total = 0, remainder = 0, d = 3;
    for (; d <= end; d *= 3) {
        long long exponent = end - d;
        int width = exponent < 10 ? (int) exponent : 10;
        long long x = 1, base = 10 % d;
        for (long long e = exponent - width; e > 0; e >>= 1) {
            if ((e & 1) != 0) x = multiply(x, base, d);
            base = multiply(base, base, d);
        }
        long long block = 0;
        for (int j = 0; j < width; ++j) {
            x *= 10;
            block = 10 * block + x / d;
            x %= d;
        }
        total += block;
        remainder = 3 * remainder + x;
    }
    return (total + remainder / (d / 3)) % 10000000000LL;
}

int main() {
    std::cout << std::setfill('0') << std::setw(10) << digits(10000000000000000LL) << '\n';
}
