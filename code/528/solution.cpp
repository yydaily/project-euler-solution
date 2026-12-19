#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long numerator(long long n, int k, int b, long long power, int used) {
    if (used == k || power >= n) {
        long long product = 1;
        for (int i = 1; i <= k; ++i)
            product = product*((n+i)%MOD)%MOD;
        return product;
    }
    long long next = power*b;
    return (numerator(n, k, b, next, used+1)
            - numerator(n-power-1, k, b, next, used+1))%MOD;
}

long long count(long long n, int k, int b) {
    long long factorial = 1, inverse = 1;
    for (int i = 1; i <= k; i++) factorial = factorial*i%MOD;
    for (long long e = MOD-2; e > 0; e >>= 1) {
        if ((e&1) != 0) inverse = inverse*factorial%MOD;
        factorial = factorial*factorial%MOD;
    }
    return (numerator(n, k, b, b, 0)+MOD)*inverse%MOD;
}

long long solve() {
    long long total = 0, n = 1;
    for (int k = 1; k <= 15; ++k) {
        n *= 10;
        if (k >= 10) total += count(n, k, k);
    }
    return total%MOD;
}

int main() {
    std::cout << solve() << '\n';
}
