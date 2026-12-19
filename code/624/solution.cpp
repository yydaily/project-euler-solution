#include <iostream>
#include <vector>

long long power(long long a, long long e, long long p) {
    long long result = 1;
    for (; e > 0; e /= 2) {
        if (e%2 == 1) result = result*a % p;
        a = a*a % p;
    }
    return result;
}

long long solve(long long n, long long p) {
    long long a = 0, b = 1, bit = 1;
    while (bit <= n/2) bit *= 2;
    for (; bit > 0; bit /= 2) {
        long long c = a*(2*b-a+p) % p;
        long long d = (a*a+b*b) % p;
        if ((n & bit) == 0) {
            a = c;
            b = d;
        } else {
            a = d;
            b = (c+d) % p;
        }
    }
    // (a,b) = (F_n,F_{n+1})
    long long t = power(2, n, p), sign = n%2 == 0 ? 1 : -1;
    long long num = ((b-a+p)*t-sign+p) % p;
    long long den = (t*t%p - (2*b-a+p)*t%p + sign+p) % p;
    long long q = num*power(den, p-2, p) % p;
    return q == 0 ? p : q;
}

int main() {
    std::cout << solve(1000000000000000000LL, 1000000009) << '\n';
}
