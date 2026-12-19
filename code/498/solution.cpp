#include <iostream>
#include <vector>

const long long MOD = 999999937;

long long inverse(long long a) {
    long long result = 1;
    for (long long e = MOD-2; e > 0; e >>= 1) {
        if ((e&1) != 0) result = result*a%MOD;
        a = a*a%MOD;
    }
    return result;
}

long long choose(long long n, long long k) {
    // Lucas: one small binomial coefficient per base-MOD digit.
    long long top = 1, bottom = 1;
    while (k > 0) {
        long long a = n%MOD, b = k%MOD;
        if (b > a) return 0;
        if (a-b < b) b = a-b;
        for (long long j = 1; j <= b; j++) {
            top = top*(a-j+1)%MOD;
            bottom = bottom*j%MOD;
        }
        n /= MOD;
        k /= MOD;
    }
    return top*inverse(bottom)%MOD;
}

long long coefficient(long long n, long long m, long long d) {
    return choose(n,d)*choose(n-d-1,m-d-1)%MOD;
}

int main() {
    std::cout << coefficient(10000000000000LL, 1000000000000LL, 10000) << '\n';
}
