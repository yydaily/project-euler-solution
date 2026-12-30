#include <iostream>

constexpr int N = 2000;
constexpr long long MOD = 20092010;

int main() {
    long long a[N]{};
    a[0] = 1;
    long long target = 1000000000000000000LL;
    for (long long bit = 1LL << 59; bit > 0; bit >>= 1) {
        long long c[2 * N]{};
        for (int i = 0; i < N; ++i) {
            if (a[i] == 0) continue;  // Early powers are sparse.
            c[2 * i] += a[i] * a[i];
            for (int j = 0; j < i; ++j) c[i + j] += 2 * a[i] * a[j];
        }
        // x^N = x + 1. Each high term reduces in one step.
        for (int i = N; i < 2 * N - 1; ++i) {
            c[i - N] += c[i];
            c[i - N + 1] += c[i];
        }
        for (int i = 0; i < N; ++i) a[i] = c[i] % MOD;
        if ((target & bit) != 0) {
            long long last = a[N - 1];
            for (int i = N - 1; i > 0; --i) a[i] = a[i - 1];
            a[0] = last;
            a[1] = (a[1] + last) % MOD;
        }
    }
    long long sum = 0;
    for (long long v : a) sum += v;
    std::cout << sum % MOD << '\n';
}
