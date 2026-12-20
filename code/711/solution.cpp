#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long power(long long x, int k) {
    long long y = 1;
    for (; k > 0; k >>= 1) {
        if ((k & 1) != 0) y = y * x % MOD;
        x = x * x % MOD;
    }
    return y;
}

long long solve(int n) {
    int k = n / 2;
    long long a = power(2, k), b = a * a % MOD, c = a * b % MOD;
    long long regular = ((c - a) * 166666668 + b - a) % MOD;
    long long special = (2 * (b - 1) * 333333336 - k) % MOD;
    long long extra = n % 2 == 0 ? b : regular + c;
    return (regular + special + extra + 3 * MOD) % MOD;
}

int main() {
    std::cout << solve(12345678) << '\n';
}
