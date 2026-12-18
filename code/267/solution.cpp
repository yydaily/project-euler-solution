#include <array>
#include <iomanip>
#include <iostream>

// 6000^1000 has fewer than 3780 decimal digits.
constexpr long long base = 1000000000;
using Number = std::array<int, 420>;

void multiply(Number& a, int k) {
    long long carry = 0;
    for (int i = int(a.size()) - 1; i >= 0; --i) {
        long long value = 1LL * a[i] * k + carry;
        a[i] = value % base;
        carry = value / base;
    }
}

void divide(Number& a, int k) {
    long long rem = 0;
    for (int& x : a) {
        long long value = rem * base + x;
        x = value / k;
        rem = value % k;
    }
}

void add(Number& a, const Number& b) {
    int carry = 0;
    for (int i = int(a.size()) - 1; i >= 0; --i) {
        int value = a[i] + b[i] + carry;
        a[i] = value % base;
        carry = value / base;
    }
}

int main() {
    Number target{};
    target.back() = 1;
    multiply(target, base);
    for (int i = 0; i < 1000; ++i) multiply(target, 2000);

    int low = 333, high = 1000;
    while (high - low > 1) {
        int w = (low + high) / 2;
        Number value{};
        value.back() = 1;
        for (int i = 0; i < w; ++i) multiply(value, 6 * w);
        for (int i = w; i < 1000; ++i) multiply(value, 3 * (1000 - w));
        if (value >= target) high = w;
        else low = w;
    }

    Number favorable{}, choose{}, half{};
    choose.back() = half.back() = 1;
    for (int w = 1000; w >= high; --w) {
        add(favorable, choose);
        multiply(choose, w);
        divide(choose, 1001 - w);
    }
    // Round (10^12 * favorable + 2^999) / 2^1000 down.
    for (int i = 0; i < 12; ++i) multiply(favorable, 10);
    for (int i = 0; i < 999; ++i) multiply(half, 2);
    add(favorable, half);
    for (int i = 0; i < 1000; ++i) divide(favorable, 2);
    long long scaled = favorable[favorable.size() - 2] * base + favorable.back();
    std::cout << "0." << std::setw(12) << std::setfill('0') << scaled << '\n';
}
