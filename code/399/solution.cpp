#include <algorithm>
#include <cmath>
#include <cstdio>
#include <stdexcept>
#include <vector>

long long multiply(long long a, long long b, long long mod) {
    if (mod <= 5000000) return a * b % mod;
    // Only the final 16-digit suffix needs overflow-safe multiplication.
    long long result = 0;
    while (b > 0) {
        if ((b & 1) != 0) result = (result + a) % mod;
        a = 2 * a % mod;
        b >>= 1;
    }
    return result;
}

long long fib(int n, long long mod) {
    long long a = 0, b = 1;
    int bit = 1;
    while (bit <= n / 2) bit *= 2;
    for (; bit != 0; bit >>= 1) {
        long long c = multiply(a, (2 * b - a + mod) % mod, mod);
        long long d = (multiply(a, a, mod) + multiply(b, b, mod)) % mod;
        a = (n & bit) == 0 ? c : d;
        b = (n & bit) == 0 ? d : (c + d) % mod;
    }
    return a;
}

int rank(int p) {
    if (p == 5) return 5;
    int r = (p % 5 == 1 || p % 5 == 4) ? p - 1 : p + 1;
    int rest = r;
    for (int q = 2; q * q <= rest; q += (q == 2 ? 1 : 2)) {
        if (rest % q != 0) continue;
        while (rest % q == 0) rest /= q;
        while (r % q == 0 && fib(r / q, p) == 0) r /= q;
    }
    if (rest > 1 && fib(r / rest, p) == 0) r /= rest;
    return r;
}

int findIndex(int target) {
    int limit = 160000000, cap = limit / 32;
    std::vector<bool> composite(cap + 1);
    std::vector<int> steps;
    for (int p = 2; p <= cap; ++p) {
        if (composite[p]) continue;
        if (p <= cap / p)
            for (int j = p * p; j <= cap; j += p) composite[j] = true;
        long long step = (long long)p * rank(p);
        if (step <= limit) steps.push_back((int) step);
    }
    // Each segment represents [start, start+size), with offsets from zero.
    constexpr int block = 2000000;
    for (int start = 1; start <= limit; start += block) {
        int size = std::min(block, limit + 1 - start);
        std::vector<bool> excluded(size);
        for (int step : steps) {
            int first = (step - start % step) % step;
            for (int i = first; i < size; i += step) excluded[i] = true;
        }
        for (int i = 0; i < size; ++i)
            if (!excluded[i] && --target == 0) return start + i;
    }
    throw std::out_of_range("Increase the index bound");
}

int main() {
    int n = findIndex(100000000);
    double root = std::sqrt(5.0);
    double x = n * std::log10((1 + root) / 2) - std::log10(root);
    std::printf("%016lld,%.1fe%d\n", fib(n, 10000000000000000LL),
                std::pow(10.0, x - (int)x), (int)x);
}
