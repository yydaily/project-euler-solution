#include <iostream>

long long solve(int n) {
    const long long mod = 900497239;
    if (n < 2) return 0;
    long long older = 0, last = 2, sum = 2, power = 2;
    for (int m = 3; m <= n; ++m) {
        long long block = (8*older + power*(2*power+4)) % mod;
        sum = (sum + block) % mod;
        older = last;
        last = block;
        power = 2*power % mod;
    }
    return sum;
}

int main() {
    std::cout << solve(10000) << '\n';
}
