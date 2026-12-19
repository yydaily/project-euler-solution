#include <iostream>
#include <vector>
#include <stdexcept>

const int MOD = 1000000007;

long long power(long long a, int e) {
    long long r = 1;
    for (; e > 0; e /= 2) {
        if (e%2 == 1) r = r*a%MOD;
        a = a*a%MOD;
    }
    return r;
}

long long paths(int a, int b, int k) {
    long long num = 1, den = 1, lo = 1, hi = power(k, a);
    for (int i = 1; i <= b; ++i) {
        if (k == 1) {
            num = num*(a+i)%MOD;
            den = den*i%MOD;
        } else {
            lo = lo*k%MOD;
            hi = hi*k%MOD;
            num = num*(hi-1)%MOD;
            den = den*(lo-1)%MOD;
        }
    }
    if (den == 0) throw std::logic_error("zero denominator");
    return num*power(den, MOD-2)%MOD;
}

long long solve() {
    long long total = 0;
    for (int k = 1, x = 10; k <= 7; ++k, x *= 10)
        total += paths(x+k, x+k, k);
    return total%MOD;
}

int main() {
    std::cout << solve() << '\n';
}
