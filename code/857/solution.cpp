#include <iostream>

long long solve(int n) {
    const long long mod = 1000000007;
    const long long four = 750000006, five = 700000005;  // 18/4! and 12/5!
    long long a = 1, b = 0, c = 0, d = 0, e = 0, factorial = 1;
    for (int i = 1; i <= n; ++i) {
        long long next = (a+b+c+four*d+five*e)%mod;
        e = d;
        d = c;
        c = b;
        b = a;
        a = next;
        factorial = factorial*i%mod;
    }
    return a*factorial%mod;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
