#include <iostream>

const long long MOD = 1000000007;

long long modPower(long long base, int exponent) {
    long long result = 1;
    for (; exponent > 0; exponent >>= 1) {
        if ((exponent & 1) != 0) result = result*base%MOD;
        base = base*base%MOD;
    }
    return result;
}

long long coefficient(int n, int k) {
    if (k == 0) return 0;
    long long total = modPower(k,n), falling = 1, factorial = 1;
    for (int j = 1; j < k; ++j) {
        // Keep the partial sum multiplied by j!, clearing all denominators.
        falling = (MOD-falling)*(n+2-j)%MOD;
        factorial = factorial*j%MOD;
        total = (total*j + falling*modPower(k-j,n))%MOD;
    }
    return total*modPower(factorial, MOD-2)%MOD;
}

int main() {
    std::cout << coefficient(10000000, 4000000) << '\n';
}
