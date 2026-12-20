#include <iostream>
#include <vector>

long long solve(int n) {
    const long long mod = 1000000033;
    long long numerator = 1, paths = 1, hooks = 1, odd = 1, power = 1;
    long long count = 0, total = 0;
    for (int layer = 1; layer <= n; ++layer) {
        power = 2 * power % mod;
        paths = paths * (power - 1) % mod;
        odd = odd * (2 * layer - 1) % mod;
        numerator = numerator * paths % mod;
        for (int j = 0; j < layer; ++j) {
            ++count;
            numerator = numerator * count % mod;
        }
        hooks = hooks * odd % mod;
        total = (total * odd + numerator) % mod;
    }
    // Divide by the common hook product once.
    for (long long e = mod - 2; e > 0; e >>= 1) {
        if ((e & 1) != 0) total = total * hooks % mod;
        hooks = hooks * hooks % mod;
    }
    return total;
}

int main() {
    std::cout << solve(10000) << '\n';
}
