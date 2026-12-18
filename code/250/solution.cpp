#include <array>
#include <iomanip>
#include <iostream>

using Int = long long;
constexpr int size = 250;
constexpr Int base = 100'000'000, mod = base * base;
using Counts = std::array<Int, size>;

int residue(int n) {
    int value = 1, power = n % size;
    for (int e = n; e; e >>= 1) {
        if (e & 1) value = value * power % size;
        power = power * power % size;
    }
    return value;
}

// Split each coefficient into two 8-digit parts to avoid overflow.
Int product(Int x, Int y) {
    Int low = (x % base) * (y % base);
    Int cross = (x / base) * (y % base) + (x % base) * (y / base);
    return (low + (cross % base) * base) % mod;
}

Counts combine(const Counts& a, const Counts& b) {
    Counts result{};
    for (int i = 0; i < size; ++i) {
        for (int j = 0; j < size; ++j) {
            Int& entry = result[(i + j) % size];
            entry = (entry + product(a[i], b[j])) % mod;
        }
    }
    return result;
}

int main() {
    // i^i mod 250 repeats every 500 terms. Keep the first 250 for the tail.
    Counts block{1}, result{};
    for (int i = 1; i <= 500; ++i) {
        int shift = residue(i);
        Counts next{};
        for (int j = 0; j < size; ++j) {
            next[j] = (block[j] + block[(j + size - shift) % size]) % mod;
        }
        block = next;
        if (i == 250) result = block;
    }
    for (int repeats = 500; repeats; repeats >>= 1) {
        if (repeats & 1) result = combine(result, block);
        if (repeats > 1) block = combine(block, block);
    }
    std::cout << std::setfill('0') << std::setw(16) << (result[0] + mod - 1) % mod << '\n';
}
